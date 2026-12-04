// Package desk는 봇 대화에 쓸 답을 글로 만든다. 숫자는 전부 core의 분석에서 온다.
// LLM은 이 글을 전하기만 하고, 직접 계산하지 않는다.
package desk

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/freekrpark/jipwatch/internal/core"
)

// Source는 desk가 쓰는 core 기능이다 (*core.App이 채운다. 테스트에서는 가짜를 쓴다).
type Source interface {
	Watchlist() ([]core.WatchItem, error)
	ComplexAnalysis(sgg, aptSeq string, area int) (core.Analysis, error)
	BuyRentPreview(sgg, aptSeq string, area, cash, years int) (core.BuyRentStart, core.BuyRentResult, error)
}

type Desk struct {
	Src Source
	Now func() time.Time
}

func New(src Source) *Desk { return &Desk{Src: src, Now: core.Now} }

const footnote = "※ 실거래 신고는 계약 후 30일 안에 하므로 최근 한두 달은 더 늘어난다. 투자 조언이 아니다."

// ---- 관심 단지 ----

// Watched는 관심 단지 목록이다.
func (d *Desk) Watched() (string, error) {
	items, err := d.Src.Watchlist()
	if err != nil {
		return "", err
	}
	if len(items) == 0 {
		return "관심 단지가 없다. 데스크톱 앱에서 단지를 관심 목록에 넣는다.", nil
	}
	var b strings.Builder
	fmt.Fprintf(&b, "관심 단지 %d곳\n", len(items))
	for _, w := range items {
		fmt.Fprintf(&b, "\n■ %s (%s) 저장된 거래 %d건", w.AptNm, w.UmdNm, w.Sales)
		if w.Latest != nil {
			fmt.Fprintf(&b, "\n  최근 %s %.0f㎡ %d층 %s", w.Latest.Date, w.Latest.Area, w.Latest.Floor, core.Eok(w.Latest.Price))
		}
	}
	return b.String(), nil
}

// find는 이름 일부로 관심 단지를 찾는다. 띄어쓰기와 대소문자는 무시한다.
// 이름이 비어 있고 관심 단지가 하나면 그 단지다.
func (d *Desk) find(name string) (core.WatchItem, error) {
	items, err := d.Src.Watchlist()
	if err != nil {
		return core.WatchItem{}, err
	}
	if len(items) == 0 {
		return core.WatchItem{}, errors.New("관심 단지가 없다. 데스크톱 앱에서 먼저 넣는다")
	}
	q := norm(name)
	if q == "" {
		if len(items) == 1 {
			return items[0], nil
		}
		return core.WatchItem{}, fmt.Errorf("어느 단지인지 모르겠다. 관심 단지: %s", names(items))
	}
	var hit []core.WatchItem
	for _, w := range items {
		if norm(w.AptNm) == q { // 정확히 같은 이름이 있으면 그것
			return w, nil
		}
		if strings.Contains(norm(w.AptNm), q) || strings.Contains(norm(w.UmdNm+w.AptNm), q) {
			hit = append(hit, w)
		}
	}
	switch len(hit) {
	case 1:
		return hit[0], nil
	case 0:
		return core.WatchItem{}, fmt.Errorf("%q는 관심 단지에 없다 (관심 단지만 볼 수 있다). 관심 단지: %s", name, names(items))
	}
	return core.WatchItem{}, fmt.Errorf("%q에 맞는 단지가 여럿이다: %s", name, names(hit))
}

func norm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), "")) }

func names(items []core.WatchItem) string {
	var s []string
	for _, w := range items {
		s = append(s, w.AptNm+"("+w.UmdNm+")")
	}
	return strings.Join(s, ", ")
}

// analysis는 단지를 찾아 분석한다. area가 0이거나 그 평형이 없으면 가장 많이 거래된 평형이다.
func (d *Desk) analysis(name string, area int) (core.WatchItem, core.Analysis, string, error) {
	w, err := d.find(name)
	if err != nil {
		return w, core.Analysis{}, "", err
	}
	an, err := d.Src.ComplexAnalysis(w.SggCd, w.AptSeq, area)
	if err != nil {
		return w, an, "", err
	}
	if len(an.Types) == 0 {
		return w, an, "", fmt.Errorf("%s는 저장된 매매 거래가 없다. /sync로 받거나 데스크톱 앱에서 받는다", w.AptNm)
	}
	note := ""
	if area != 0 && area != an.Area {
		note = fmt.Sprintf("%d㎡ 거래가 없어서 가장 많이 거래된 %d㎡로 봤다.\n", area, an.Area)
	}
	return w, an, note, nil
}

func typesLine(ts []core.TypeCount) string {
	var s []string
	for _, t := range ts {
		s = append(s, fmt.Sprintf("%d㎡ %d건", t.Area, t.Sales))
	}
	return strings.Join(s, ", ")
}

// ---- 단지 분석 ----

// Complex는 단지 한 평형의 분석이다: 최근 가격, 고점·바닥, 추세, 구 대비, 전세가율, PIR, 거시 지표 대비.
func (d *Desk) Complex(name string, area int) (string, error) {
	w, an, note, err := d.analysis(name, area)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(note)
	fmt.Fprintf(&b, "■ %s (%s) 전용 %d㎡\n", w.AptNm, w.UmdNm, an.Area)
	fmt.Fprintf(&b, "평형별 정상 거래: %s\n", typesLine(an.Types))

	s := an.Summary
	if s.RecentMedian > 0 {
		fmt.Fprintf(&b, "- 최근 중간값 %s (%s~, %d건)\n", core.Eok(s.RecentMedian), s.RecentFrom, s.RecentSales)
	} else {
		b.WriteString("- 최근 거래가 적어서 최근 중간값이 없다\n")
	}
	if s.Peak != nil {
		fmt.Fprintf(&b, "- 고점 %s (%s)", core.Eok(s.Peak.Price), s.Peak.Month)
		if s.RecentMedian > 0 {
			fmt.Fprintf(&b, ", 지금은 고점 대비 %+.1f%%", s.FromPeak)
		}
		b.WriteString("\n")
	}
	if s.Trough != nil {
		fmt.Fprintf(&b, "- 바닥 %s (%s)", core.Eok(s.Trough.Price), s.Trough.Month)
		if s.RecentMedian > 0 {
			fmt.Fprintf(&b, ", 지금은 바닥 대비 %+.1f%%", s.FromTrough)
		}
		b.WriteString("\n")
	}
	if g := core.GrowthOf(an.Trend); g.Since != "" {
		fmt.Fprintf(&b, "- 연평균 상승률: %s 이후 %+.1f%%", g.Since, g.All)
		if g.Recent5 != 0 {
			fmt.Fprintf(&b, ", 최근 5년 %+.1f%%", g.Recent5)
		}
		b.WriteString("\n")
	}
	if line := recentTrend(an.Trend, 6); line != "" {
		b.WriteString("- 월별 추세(중간값): " + line + "\n")
	}

	if r := an.Relative; r.Enough {
		fmt.Fprintf(&b, "- 같은 구 비슷한 평형 대비 %+.1f%% (평소 %+.1f%%) → %s\n", r.Current, r.Usual, level(r.Z, "비싸게", "싸게"))
	}
	if j := an.Jeonse; j.Enough {
		fmt.Fprintf(&b, "- 전세가율 %.1f%% (평소 %.1f%%) → %s\n", j.Current, j.Usual, level(j.Z, "높게", "낮게"))
	}
	if j := an.Jeonse; j.RecentJeonse > 0 {
		fmt.Fprintf(&b, "- 최근 전세 중간값 %s (%s~, %d건)\n", core.Eok(j.RecentJeonse), j.RecentFrom, j.RecentLeases)
	}
	if p := an.PIR; p.Enough {
		fmt.Fprintf(&b, "- PIR(가구소득 대비 집값) %.1f년 (평소 %.1f년) → %s\n", p.Current, p.Usual, level(p.Z, "비싸게", "싸게"))
	}
	var macro []string
	if an.M2.Enough {
		macro = append(macro, "통화량(M2) 대비 "+level(an.M2.Z, "비싸게", "싸게"))
	}
	if an.CPI.Enough {
		macro = append(macro, "물가 대비 "+level(an.CPI.Z, "비싸게", "싸게"))
	}
	if an.Gold.Enough {
		macro = append(macro, "금값 대비 "+level(an.Gold.Z, "비싸게", "싸게"))
	}
	if len(macro) > 0 {
		b.WriteString("- " + strings.Join(macro, ", ") + "\n")
	}
	b.WriteString("(판단 기준: 평소보다 1 표준편차 넘게 벗어나면 '평소보다 ~', 아니면 '평소 수준')\n")
	b.WriteString(footnote)
	return b.String(), nil
}

// recentTrend는 거래가 있는 최근 n개월의 중간값이다. 앞뒤 달을 넓게 본 달은 ~ 표시.
func recentTrend(points []core.TrendPoint, n int) string {
	var s []string
	for i := len(points) - 1; i >= 0 && len(s) < n; i-- {
		p := points[i]
		if p.Median <= 0 {
			continue
		}
		wide := ""
		if p.Wide() {
			wide = "~"
		}
		s = append(s, fmt.Sprintf("%s %s%s", p.Month, wide, core.Eok(p.Median)))
	}
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
	return strings.Join(s, " / ")
}

func level(z float64, high, low string) string {
	switch {
	case z > 1:
		return "평소보다 " + high
	case z < -1:
		return "평소보다 " + low
	}
	return "평소 수준"
}

// ---- 최근 거래 ----

// Trades는 최근 months개월에 계약된 거래다 (최신순, 최대 20건). 분석에서 뺀 거래는 이유를 붙인다.
func (d *Desk) Trades(name string, area, months int) (string, error) {
	if months <= 0 {
		months = 3
	}
	if months > 36 {
		months = 36
	}
	w, an, note, err := d.analysis(name, area)
	if err != nil {
		return "", err
	}
	since := d.Now().AddDate(0, -months, 0).Format("2006-01-02")
	var rows []core.Classified
	for _, c := range an.Trades {
		if c.Trade.Date >= since {
			rows = append(rows, c)
		}
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].Trade.Date > rows[j].Trade.Date })

	var b strings.Builder
	b.WriteString(note)
	fmt.Fprintf(&b, "■ %s 전용 %d㎡ 최근 %d개월 거래 %d건 (%s 이후 계약)\n", w.AptNm, an.Area, months, len(rows), since)
	if len(rows) == 0 {
		b.WriteString("거래 없음. 다른 평형: " + typesLine(an.Types) + "\n")
	}
	for i, c := range rows {
		if i == 20 {
			fmt.Fprintf(&b, "외 %d건\n", len(rows)-20)
			break
		}
		t := c.Trade
		fmt.Fprintf(&b, "- %s %d층 %s", t.Date, t.Floor, core.Eok(t.Price))
		if c.Reason != "" {
			fmt.Fprintf(&b, " (분석 제외: %s)", core.ReasonLabel(c.Reason))
		}
		b.WriteString("\n")
	}
	if an.Summary.RecentMedian > 0 {
		fmt.Fprintf(&b, "참고: 최근 중간값 %s\n", core.Eok(an.Summary.RecentMedian))
	}
	b.WriteString(footnote)
	return b.String(), nil
}

// ---- 매수 vs 전세 ----

// BuyRent는 매수와 전세의 한 해 비용을 비교한다. cash, years가 0이면 앱에 저장된 값을 쓴다 (만원 단위).
func (d *Desk) BuyRent(name string, area, cash, years int) (string, error) {
	w, an, note, err := d.analysis(name, area)
	if err != nil {
		return "", err
	}
	st, r, err := d.Src.BuyRentPreview(w.SggCd, w.AptSeq, an.Area, cash, years)
	if err != nil {
		return "", err
	}
	in := st.Input
	if in.Price <= 0 {
		return "", fmt.Errorf("%s %d㎡는 최근 매매 중간값이 없어서 계산할 수 없다", w.AptNm, an.Area)
	}
	if in.Jeonse <= 0 {
		return "", fmt.Errorf("%s %d㎡는 최근 전세 거래가 없어서 계산할 수 없다", w.AptNm, an.Area)
	}
	if in.Cash <= 0 {
		return "", errors.New("보유 현금을 알아야 계산한다. 사용자에게 보유 현금을 물어본다")
	}

	var b strings.Builder
	b.WriteString(note)
	fmt.Fprintf(&b, "■ %s 전용 %d㎡ 매수 vs 전세 (한 해 비용)\n", w.AptNm, in.Area)
	fmt.Fprintf(&b, "가정: 매매 %s, 전세 %s, 보유 현금 %s, %d년 보유\n", core.Eok(in.Price), core.Eok(in.Jeonse), core.Eok(in.Cash), in.Years)
	fmt.Fprintf(&b, "      주담대 %.1f%%, 전세대출 %.1f%%, 현금 기회비용 %.1f%%, 유지보수 %.1f%%\n", in.LoanRate, in.JeonseRate, in.OppRate, in.MaintRate)

	b.WriteString("\n매수")
	if r.Loan > 0 {
		fmt.Fprintf(&b, " (대출 %s)", core.Eok(r.Loan))
	}
	b.WriteString("\n")
	for _, l := range r.Buy {
		fmt.Fprintf(&b, "- %s %s\n", l.Label, core.Eok(l.Amount))
	}
	fmt.Fprintf(&b, "= 연 %s\n", core.Eok(r.BuyTotal))
	b.WriteString("\n전세\n")
	for _, l := range r.Rent {
		fmt.Fprintf(&b, "- %s %s\n", l.Label, core.Eok(l.Amount))
	}
	fmt.Fprintf(&b, "= 연 %s\n", core.Eok(r.RentTotal))

	fmt.Fprintf(&b, "\n손익분기: 집값이 연 %.1f%%보다 더 오르면 매수가 유리하다.\n", r.BreakEven)
	var sens []string
	for _, s := range r.Sensitivity {
		sens = append(sens, fmt.Sprintf("기회비용 %.0f%%면 %.1f%%", s.OppRate, s.BreakEven))
	}
	if len(sens) > 0 {
		b.WriteString("(" + strings.Join(sens, ", ") + ")\n")
	}
	if g := st.Growth; g.Since != "" {
		fmt.Fprintf(&b, "참고: 이 단지 연평균 상승률 %s 이후 %+.1f%%", g.Since, g.All)
		if g.Recent5 != 0 {
			fmt.Fprintf(&b, ", 최근 5년 %+.1f%%", g.Recent5)
		}
		b.WriteString(" (과거 상승률이 앞으로도 같다는 보장은 없다)\n")
	}
	if r.TaxEstimated {
		b.WriteString("보유세는 공시가격을 시세의 70%로 어림한 추정이다.\n")
	}
	b.WriteString("가정은 데스크톱 앱의 매수 vs 전세 화면에서 바꿀 수 있다. 투자 조언이 아니다.")
	return b.String(), nil
}
