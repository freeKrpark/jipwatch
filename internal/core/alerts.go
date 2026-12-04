package core

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/freekrpark/jipwatch/internal/molit"
)

// OutlierPct는 이상 거래 기준이다: 같은 평형 추세선에서 ±10% 넘게 벗어난 정상 거래.
const OutlierPct = 10.0

const (
	AlertNew      = "new"      // 새로 신고된 거래
	AlertCanceled = "canceled" // 전에 받은 거래가 해제로 바뀜
)

// TradeAlert는 관심 단지에 생긴 거래 하나와, 같은 평형 추세선과의 비교다.
type TradeAlert struct {
	Kind   string
	Trade  molit.Trade
	Area   int    // 평형: 전용면적 정수 부분
	Reason string // 분석에서 빼는 이유 (직거래, 1~2층 등). 빈 값이면 정상 거래

	Median      int     // 추세선 중간값 (만원). 0이면 비교할 추세선이 없다
	MedianMonth string  // 비교한 추세선의 달 ("2026-11")
	Diff        float64 // (가격 ÷ 추세선 − 1) × 100
	Outlier     bool
}

// tradeAlerts는 동기화로 생긴 거래 중 관심 단지 것만 골라 알림으로 만든다.
// history는 단지별 전체 거래(이번에 받은 것 포함)다. 추세선은 이 거래를 뺀 나머지로 그린다.
func tradeAlerts(kind string, trades []molit.Trade, watched map[string]bool, history map[string][]molit.Trade) []TradeAlert {
	var out []TradeAlert
	for _, t := range trades {
		if !watched[t.AptSeq] {
			continue
		}
		a := TradeAlert{Kind: kind, Trade: t, Area: unitType(t.Area), Reason: reject(t)}
		if kind == AlertCanceled {
			a.Reason = "" // 해제 알림에서는 '해제됨'이 이유라서 따로 적지 않는다
		}

		var rows []Classified
		skipped := false
		for _, h := range history[t.AptSeq] {
			if unitType(h.Area) != a.Area {
				continue
			}
			if !skipped && sameSale(h, t) {
				skipped = true // 이 거래 자체는 추세선에서 뺀다 (한 번만)
				continue
			}
			rows = append(rows, Classified{Trade: h, Reason: reject(h)})
		}
		if p, ok := trendAt(trend(rows), monthOf(t.Date)); ok {
			a.Median, a.MedianMonth = p.Median, p.Month
			a.Diff = pct(t.Price, p.Median)
		}
		a.Outlier = kind == AlertNew && a.Reason == "" && a.Median > 0 && math.Abs(a.Diff) >= OutlierPct
		out = append(out, a)
	}
	return out
}

// sameSale는 저장소가 같은 거래로 보는 기준(saleKey)과 같다. 해제 여부는 보지 않는다.
func sameSale(a, b molit.Trade) bool {
	return a.AptSeq == b.AptSeq && a.Date == b.Date && math.Abs(a.Area-b.Area) < 0.001 &&
		a.Floor == b.Floor && a.Price == b.Price && a.Direct == b.Direct
}

func monthOf(date string) string {
	if len(date) >= 7 {
		return date[:7]
	}
	return date
}

// trendAt은 그 달의 추세선이다. 그 달 값이 없으면(최근 달에 다른 거래가 없을 때)
// 6개월 안의 가장 가까운 앞선 달을 쓴다.
func trendAt(points []TrendPoint, month string) (TrendPoint, bool) {
	var best TrendPoint
	found := false
	for _, p := range points {
		if p.Median == 0 || p.Month > month {
			continue
		}
		if p.Month < addMonths(month, -trendMaxRadius) {
			continue
		}
		if !found || p.Month > best.Month {
			best, found = p, true
		}
	}
	return best, found
}

// Text는 알림 한 건을 사람이 읽는 글로 쓴다.
func (a TradeAlert) Text() string {
	t := a.Trade
	var b strings.Builder
	switch {
	case a.Kind == AlertCanceled:
		b.WriteString("❌ 해제")
	case a.Outlier:
		b.WriteString("⚠️ 이상 거래")
	default:
		b.WriteString("🏠 새 거래")
	}
	fmt.Fprintf(&b, " · %s %d㎡ %d층\n", t.AptNm, a.Area, t.Floor)
	fmt.Fprintf(&b, "  %s · 계약 %s", Eok(t.Price), t.Date)
	if a.Kind == AlertCanceled && t.CanceledOn != "" {
		fmt.Fprintf(&b, " · 해제 %s", t.CanceledOn)
	}
	b.WriteString("\n")
	switch {
	case a.Reason != "":
		fmt.Fprintf(&b, "  분석 제외: %s", ReasonLabel(a.Reason))
	case a.Median > 0:
		fmt.Fprintf(&b, "  추세선 %s(%s) 대비 %+.1f%%", Eok(a.Median), a.MedianMonth, a.Diff)
		if a.Outlier {
			fmt.Fprintf(&b, " — ±%.0f%% 밖", OutlierPct)
		}
	default:
		b.WriteString("  비교할 추세선이 없다 (같은 평형 거래가 적다)")
	}
	return b.String()
}

// AlertsText는 한 번 동기화한 결과를 메시지 하나로 묶는다. 알릴 게 없으면 빈 문자열.
func AlertsText(alerts []TradeAlert, now time.Time) string {
	if len(alerts) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "jipwatch · 관심 단지 실거래 (%s)\n", now.In(kst).Format("01-02 15:04"))
	for _, a := range alerts {
		b.WriteString("\n")
		b.WriteString(a.Text())
		b.WriteString("\n")
	}
	b.WriteString("\n※ 실거래 신고는 계약 후 30일 안에 하므로 늦게 들어온 예전 계약도 '새 거래'로 온다. 투자 조언이 아니다.")
	return b.String()
}

// ReasonLabel은 분석 제외 사유 코드를 한글로 쓴다.
func ReasonLabel(code string) string {
	switch code {
	case reasonDirect:
		return "직거래"
	case reasonLowFloor:
		return "1~2층"
	case reasonCanceled:
		return "해제된 거래"
	}
	return code
}

// Eok은 만원 단위 가격을 "24억 3,000만" 꼴로 쓴다.
func Eok(manwon int) string {
	if manwon < 0 {
		return "-" + Eok(-manwon)
	}
	eok, rest := manwon/10000, manwon%10000
	switch {
	case eok == 0:
		return commaInt(rest) + "만"
	case rest == 0:
		return fmt.Sprintf("%d억", eok)
	default:
		return fmt.Sprintf("%d억 %s만", eok, commaInt(rest))
	}
}

func commaInt(n int) string {
	s := fmt.Sprint(n)
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	return b.String()
}
