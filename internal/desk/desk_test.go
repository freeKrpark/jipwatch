package desk

import (
	"strings"
	"testing"
	"time"

	"github.com/freekrpark/jipwatch/internal/core"
	"github.com/freekrpark/jipwatch/internal/molit"
)

type fake struct {
	items    []core.WatchItem
	an       core.Analysis
	gotArea  int
	start    core.BuyRentStart
	result   core.BuyRentResult
	gotCash  int
	gotYears int
}

func (f *fake) Watchlist() ([]core.WatchItem, error) { return f.items, nil }

func (f *fake) ComplexAnalysis(_, _ string, area int) (core.Analysis, error) {
	f.gotArea = area
	return f.an, nil
}

func (f *fake) BuyRentPreview(_, _ string, _, cash, years int) (core.BuyRentStart, core.BuyRentResult, error) {
	f.gotCash, f.gotYears = cash, years
	st := f.start
	if cash > 0 {
		st.Input.Cash = cash
	}
	return st, f.result, nil
}

func newFake() *fake {
	tr := func(date string, price, floor int, reason string) core.Classified {
		return core.Classified{Trade: molit.Trade{Date: date, Price: price, Floor: floor, Area: 84.9}, Reason: reason}
	}
	return &fake{
		items: []core.WatchItem{
			{AptSeq: "1", AptNm: "래미안 대치팰리스", SggCd: "11680", UmdNm: "대치동"},
			{AptSeq: "2", AptNm: "은마", SggCd: "11680", UmdNm: "대치동"},
			{AptSeq: "3", AptNm: "래미안 퍼스티지", SggCd: "11650", UmdNm: "반포동"},
		},
		an: core.Analysis{
			Types: []core.TypeCount{{Area: 84, Sales: 40}, {Area: 59, Sales: 12}},
			Area:  84,
			Trades: []core.Classified{
				tr("2026-06-01", 300000, 10, ""),
				tr("2026-11-02", 330000, 12, ""),
				tr("2026-11-20", 250000, 3, "direct"),
				tr("2026-10-05", 320000, 7, ""),
			},
			Trend: []core.TrendPoint{
				{Month: "2021-11", Median: 250000, Sales: 3, Radius: 3},
				{Month: "2026-10", Median: 320000, Sales: 3, Radius: 3},
				{Month: "2026-11", Median: 330000, Sales: 2, Radius: 6},
			},
			Summary: core.Summary{RecentMedian: 325000, RecentSales: 4, RecentFrom: "2026-06",
				Peak: &core.Mark{Month: "2026-11", Price: 330000}, FromPeak: -1.5},
			Relative: core.Relative{Enough: true, Current: 25, Usual: 10, Z: 1.8},
			Jeonse:   core.JeonseRatio{Enough: true, Current: 40, Usual: 45, Z: -0.5, RecentJeonse: 130000, RecentLeases: 9, RecentFrom: "2026-06"},
		},
		start: core.BuyRentStart{
			Input:  core.BuyRentInput{Price: 325000, Jeonse: 130000, Area: 84, LoanRate: 4.5, JeonseRate: 4.1, OppRate: 3, MaintRate: 0.5, Years: 10},
			Growth: core.Growth{Since: "2016-01", All: 6.2, Recent5: 4.1},
		},
		result: core.BuyRentResult{
			Loan: 200000, Buy: []core.CostLine{{Label: "대출 이자", Amount: 9000}}, BuyTotal: 15000,
			Rent: []core.CostLine{{Label: "보증금에 묶인 현금의 기회비용", Amount: 3900}}, RentTotal: 3900,
			BreakEven: 3.4, Sensitivity: []core.Sensitivity{{OppRate: 3, BreakEven: 3.4}, {OppRate: 5, BreakEven: 2.9}},
			TaxEstimated: true,
		},
	}
}

func newDesk(f *fake) *Desk {
	return &Desk{Src: f, Now: func() time.Time { return time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC) }}
}

func TestFind(t *testing.T) {
	d := newDesk(newFake())
	cases := map[string]string{"은마": "2", "대치팰리스": "1", "반포동래미안": "3", "래미안퍼스티지": "3"}
	for q, want := range cases {
		w, err := d.find(q)
		if err != nil || w.AptSeq != want {
			t.Errorf("%q: got %+v, %v", q, w, err)
		}
	}
	if _, err := d.find("래미안"); err == nil || !strings.Contains(err.Error(), "여럿") {
		t.Errorf("둘 다 맞으면 되묻는다: %v", err)
	}
	if _, err := d.find("헬리오시티"); err == nil || !strings.Contains(err.Error(), "관심 단지에 없다") {
		t.Errorf("없는 단지: %v", err)
	}
	if _, err := d.find(""); err == nil {
		t.Error("관심 단지가 여럿이면 이름이 필요하다")
	}
}

func TestComplex(t *testing.T) {
	f := newFake()
	s, err := newDesk(f).Complex("은마", 59)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"59㎡ 거래가 없어서 가장 많이 거래된 84㎡로 봤다", // 가짜는 항상 84를 돌려준다
		"평형별 정상 거래: 84㎡ 40건, 59㎡ 12건",
		"최근 중간값 32억 5,000만 (2026-06~, 4건)",
		"고점 대비 -1.5%",
		"2026-10 32억 / 2026-11 ~33억",
		"평소보다 비싸게",
		"전세가율 40.0% (평소 45.0%) → 평소 수준",
		"최근 전세 중간값 13억",
		"투자 조언이 아니다",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("%q가 없다:\n%s", want, s)
		}
	}
	if f.gotArea != 59 {
		t.Errorf("평형을 넘긴다: %d", f.gotArea)
	}
}

func TestTrades(t *testing.T) {
	s, err := newDesk(newFake()).Trades("은마", 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	// 2026-09-04 이후: 11-20, 11-02, 10-05 (최신순), 06-01은 빠진다
	i1, i2, i3 := strings.Index(s, "2026-11-20"), strings.Index(s, "2026-11-02"), strings.Index(s, "2026-10-05")
	if !(i1 > 0 && i1 < i2 && i2 < i3) || strings.Contains(s, "2026-06-01") {
		t.Errorf("최근 3개월 최신순:\n%s", s)
	}
	if !strings.Contains(s, "25억 (분석 제외: 직거래)") || !strings.Contains(s, "거래 3건") {
		t.Errorf("제외 사유:\n%s", s)
	}
}

func TestBuyRent(t *testing.T) {
	f := newFake()
	d := newDesk(f)
	if _, err := d.BuyRent("은마", 0, 0, 0); err == nil || !strings.Contains(err.Error(), "보유 현금") {
		t.Errorf("현금을 모르면 묻는다: %v", err)
	}
	s, err := d.BuyRent("은마", 0, 150000, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"보유 현금 15억", "(대출 20억)", "= 연 1억 5,000만", "연 3.4%보다 더 오르면", "기회비용 5%면 2.9%", "최근 5년 +4.1%", "보유세는"} {
		if !strings.Contains(s, want) {
			t.Errorf("%q가 없다:\n%s", want, s)
		}
	}
	if f.gotCash != 150000 {
		t.Errorf("현금을 넘긴다: %d", f.gotCash)
	}
}
