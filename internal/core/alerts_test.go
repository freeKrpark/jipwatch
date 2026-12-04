package core

import (
	"strings"
	"testing"
	"time"

	"github.com/freekrpark/jipwatch/internal/molit"
)

func sale(date string, price, floor int) molit.Trade {
	return molit.Trade{AptSeq: "A", AptNm: "테스트아파트", SggCd: "11680", Area: 84.97, Floor: floor, Price: price, Date: date}
}

// 8~11월에 달마다 10억 근처로 2건씩: 추세선은 10억
func baseHistory() []molit.Trade {
	var h []molit.Trade
	for _, m := range []string{"2026-08", "2026-09", "2026-10", "2026-11"} {
		h = append(h, sale(m+"-05", 100000, 10), sale(m+"-15", 100000, 12))
	}
	return h
}

func TestTradeAlerts_NewNormalAndOutlier(t *testing.T) {
	normal := sale("2026-11-20", 103000, 9)  // +3%
	high := sale("2026-11-25", 112000, 15)   // +12% → 이상 거래
	h := append(baseHistory(), normal, high) // 저장소에는 이미 들어가 있다
	got := tradeAlerts(AlertNew, []molit.Trade{normal, high}, map[string]bool{"A": true}, map[string][]molit.Trade{"A": h})
	if len(got) != 2 {
		t.Fatalf("2건: %+v", got)
	}
	if got[0].Outlier || got[0].Median != 100000 || got[0].Diff < 2.9 || got[0].Diff > 3.1 {
		t.Errorf("정상 거래 +3%%: %+v", got[0])
	}
	if !got[1].Outlier || !strings.Contains(got[1].Text(), "⚠️ 이상 거래") || !strings.Contains(got[1].Text(), "+12.0%") {
		t.Errorf("이상 거래:\n%s", got[1].Text())
	}
}

func TestTradeAlerts_ExcludedNotOutlier(t *testing.T) {
	direct := sale("2026-11-20", 80000, 10)
	direct.Direct = true                // 직거래 -20%
	low := sale("2026-11-21", 80000, 1) // 1층
	h := append(baseHistory(), direct, low)
	got := tradeAlerts(AlertNew, []molit.Trade{direct, low}, map[string]bool{"A": true}, map[string][]molit.Trade{"A": h})
	for _, a := range got {
		if a.Outlier || a.Reason == "" || !(strings.Contains(a.Text(), "분석 제외: 직거래") || strings.Contains(a.Text(), "분석 제외: 1~2층")) {
			t.Errorf("분석 제외 거래는 이상 거래로 보지 않는다:\n%s", a.Text())
		}
	}
}

func TestTradeAlerts_CanceledAndNotWatched(t *testing.T) {
	c := sale("2026-10-15", 100000, 12)
	c.Canceled, c.CanceledOn = true, "2026-12-01"
	other := c
	other.AptSeq = "B"
	got := tradeAlerts(AlertCanceled, []molit.Trade{c, other}, map[string]bool{"A": true}, map[string][]molit.Trade{"A": baseHistory()})
	if len(got) != 1 {
		t.Fatalf("관심 단지 것만: %+v", got)
	}
	if s := got[0].Text(); !strings.Contains(s, "❌ 해제") || !strings.Contains(s, "해제 2026-12-01") || got[0].Outlier {
		t.Errorf("해제 알림:\n%s", s)
	}
}

func TestTradeAlerts_NewMonthUsesPreviousTrend(t *testing.T) {
	dec := sale("2026-12-02", 100000, 10) // 12월에는 다른 거래가 없다
	got := tradeAlerts(AlertNew, []molit.Trade{dec}, map[string]bool{"A": true}, map[string][]molit.Trade{"A": append(baseHistory(), dec)})
	if got[0].Median == 0 || got[0].MedianMonth != "2026-11" {
		t.Errorf("앞선 달 추세선을 쓴다: %+v", got[0])
	}
}

func TestAlertsText(t *testing.T) {
	if AlertsText(nil, time.Now()) != "" {
		t.Error("알릴 게 없으면 빈 문자열")
	}
}

func TestEok(t *testing.T) {
	cases := map[int]string{243000: "24억 3,000만", 100000: "10억", 9800: "9,800만", 1234567: "123억 4,567만"}
	for in, want := range cases {
		if got := Eok(in); got != want {
			t.Errorf("%d: got %q want %q", in, got, want)
		}
	}
}

func TestDigestText(t *testing.T) {
	h := baseHistory()
	now := time.Date(2026, 12, 7, 8, 0, 0, 0, kst)
	an := analyse(h, 84, now)
	d := digestOf("테스트아파트", an, "2026-11-10")
	if len(d.Sales) != 1 {
		t.Errorf("11-10 이후 계약 1건: %+v", d.Sales)
	}
	s := DigestText("주간 요약", now.AddDate(0, 0, -7), now, []Digest{d})
	for _, want := range []string{"주간 요약", "■ 테스트아파트 84㎡", "이 기간 새 계약 1건", "투자 조언이 아니다"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q가 없다:\n%s", want, s)
		}
	}
}
