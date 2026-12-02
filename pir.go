package main

import (
	"sort"
	"strings"

	"github.com/freekrpark/jipwatch/internal/store"
)

const pirMinMonths = 12

type PIRPoint struct {
	Month   string  `json:"month"`
	Nominal int     `json:"nominal"` // apartment price (만원)
	Income  float64 `json:"income"`  // annual income (만원)
	PIR     float64 `json:"pir"`     // years to buy
}

type PIRAnalysis struct {
	Points  []PIRPoint `json:"points"`
	Usual   float64    `json:"usual"`
	Spread  float64    `json:"spread"`
	Current float64    `json:"current"`
	Z       float64    `json:"z"`
	Enough  bool       `json:"enough"`
}

func pirAnalysis(trendPts []TrendPoint, incomeData []store.EcosPoint) PIRAnalysis {
	a := PIRAnalysis{Points: []PIRPoint{}}

	monthly := quarterToMonthly(incomeData)
	incMap := make(map[string]float64, len(monthly))
	for _, p := range monthly {
		if len(p.YM) == 6 {
			incMap[p.YM[:4]+"-"+p.YM[4:]] = p.Value
		}
	}
	if len(incMap) == 0 {
		return a
	}

	for _, p := range trendPts {
		if p.Median == 0 {
			continue
		}
		inc, ok := incMap[p.Month]
		if !ok || inc <= 0 {
			continue
		}
		// inc is monthly income in 원 (ECOS 901Y117 unit).
		// Annual income in 만원 = inc * 12 / 10000.
		annualIncome := inc * 12 / 10000
		pir := float64(p.Median) / annualIncome
		a.Points = append(a.Points, PIRPoint{
			Month:   p.Month,
			Nominal: p.Median,
			Income:  annualIncome,
			PIR:     pir,
		})
	}

	if len(a.Points) == 0 {
		return a
	}

	vals := make([]float64, len(a.Points))
	for i, p := range a.Points {
		vals[i] = p.PIR
	}
	a.Usual, a.Spread = meanSD(vals)
	a.Current = a.Points[len(a.Points)-1].PIR
	if a.Spread > 0 {
		a.Z = (a.Current - a.Usual) / a.Spread
	}
	a.Enough = len(a.Points) >= pirMinMonths
	return a
}

// quarterToMonthly expands quarterly ECOS data (TIME like "2024Q1")
// to monthly EcosPoints by repeating each quarter's value for 3 months.
func quarterToMonthly(data []store.EcosPoint) []store.EcosPoint {
	var out []store.EcosPoint
	for _, p := range data {
		ym := p.YM
		// Handle "2024Q1" → "202401","202402","202403"
		if len(ym) == 6 && strings.Contains(ym, "Q") {
			year := ym[:4]
			q := ym[5:]
			var months []string
			switch q {
			case "1":
				months = []string{year + "01", year + "02", year + "03"}
			case "2":
				months = []string{year + "04", year + "05", year + "06"}
			case "3":
				months = []string{year + "07", year + "08", year + "09"}
			case "4":
				months = []string{year + "10", year + "11", year + "12"}
			default:
				continue
			}
			for _, m := range months {
				out = append(out, store.EcosPoint{YM: m, Value: p.Value})
			}
			continue
		}
		// Already monthly — pass through.
		if len(ym) == 6 {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].YM < out[j].YM })
	return out
}
