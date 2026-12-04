package core

import (
	"fmt"
	"strings"
	"time"

	"github.com/freekrpark/jipwatch/internal/molit"
)

// Digest는 관심 단지 하나의 정기 요약이다 (주간, 월간).
type Digest struct {
	AptNm    string
	Area     int
	Summary  Summary
	Relative Relative
	Jeonse   JeonseRatio
	Sales    []molit.Trade // 기간 안에 계약된 정상 거래
}

// digestOf는 분석 결과에서 요약을 만든다. since 이후(포함) 계약된 정상 거래를 센다.
func digestOf(aptNm string, an Analysis, since string) Digest {
	d := Digest{AptNm: aptNm, Area: an.Area, Summary: an.Summary, Relative: an.Relative, Jeonse: an.Jeonse}
	for _, c := range an.Trades {
		if c.Reason == "" && c.Trade.Date >= since {
			d.Sales = append(d.Sales, c.Trade)
		}
	}
	return d
}

// DigestText는 정기 요약 메시지다. title 예: "주간 요약", "월간 요약".
func DigestText(title string, from, to time.Time, ds []Digest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📅 jipwatch %s (%s ~ %s)\n", title, from.Format("01-02"), to.Format("01-02"))
	if len(ds) == 0 {
		b.WriteString("\n관심 단지가 없다. 데스크톱 앱에서 단지를 관심 목록에 넣는다.")
		return b.String()
	}
	for _, d := range ds {
		s := d.Summary
		fmt.Fprintf(&b, "\n■ %s %d㎡\n", d.AptNm, d.Area)
		if s.RecentMedian > 0 {
			fmt.Fprintf(&b, "- 최근 중간값 %s (%s~, %d건)\n", Eok(s.RecentMedian), s.RecentFrom, s.RecentSales)
		} else {
			b.WriteString("- 최근 거래가 적어 중간값이 없다\n")
		}
		if s.Peak != nil && s.RecentMedian > 0 {
			fmt.Fprintf(&b, "- 고점 %s(%s) 대비 %+.1f%%", Eok(s.Peak.Price), s.Peak.Month, s.FromPeak)
			if s.Trough != nil {
				fmt.Fprintf(&b, ", 바닥 %s(%s) 대비 %+.1f%%", Eok(s.Trough.Price), s.Trough.Month, s.FromTrough)
			}
			b.WriteString("\n")
		}
		if r := d.Relative; r.Enough {
			fmt.Fprintf(&b, "- 구 대비 %+.1f%% (평소 %+.1f%%) → %s\n", r.Current, r.Usual, level(r.Z, "비싸게", "싸게"))
		}
		if j := d.Jeonse; j.Enough {
			fmt.Fprintf(&b, "- 전세가율 %.1f%% (평소 %.1f%%) → %s\n", j.Current, j.Usual, level(j.Z, "높게", "낮게"))
		}
		if len(d.Sales) == 0 {
			b.WriteString("- 이 기간 새 계약 없음\n")
		} else {
			fmt.Fprintf(&b, "- 이 기간 새 계약 %d건:", len(d.Sales))
			for i, t := range d.Sales {
				if i == 5 {
					fmt.Fprintf(&b, " 외 %d건", len(d.Sales)-5)
					break
				}
				fmt.Fprintf(&b, " %s(%d층, %s)", Eok(t.Price), t.Floor, t.Date[5:])
			}
			b.WriteString("\n")
		}
	}
	b.WriteString("\n※ 실거래 신고는 계약 후 30일 안에 하므로 최근 한두 달은 더 늘어난다. 투자 조언이 아니다.")
	return b.String()
}

// level은 README의 판단 기준이다: 1 표준편차를 넘으면 평소보다 높거나 낮다.
func level(z float64, high, low string) string {
	switch {
	case z > 1:
		return "평소보다 " + high
	case z < -1:
		return "평소보다 " + low
	}
	return "평소 수준"
}
