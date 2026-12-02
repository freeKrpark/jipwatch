package main

import (
	"github.com/freekrpark/jipwatch/internal/store"
)

const cpiMinMonths = 12

type CPIPoint struct {
	Month    string  `json:"month"`
	Nominal  int     `json:"nominal"`
	CPI      float64 `json:"cpi"`
	Adjusted float64 `json:"adjusted"`
}

type CPIAnalysis struct {
	Points  []CPIPoint `json:"points"`
	Usual   float64    `json:"usual"`
	Spread  float64    `json:"spread"`
	Current float64    `json:"current"`
	Z       float64    `json:"z"`
	Enough  bool       `json:"enough"`
}

func cpiAnalysis(trendPts []TrendPoint, cpiData []store.EcosPoint) CPIAnalysis {
	a := CPIAnalysis{Points: []CPIPoint{}}

	cpiMap := make(map[string]float64, len(cpiData))
	for _, p := range cpiData {
		if len(p.YM) == 6 {
			cpiMap[p.YM[:4]+"-"+p.YM[4:]] = p.Value
		}
	}
	if len(cpiMap) == 0 {
		return a
	}

	var baseCPI float64
	for _, p := range trendPts {
		if p.Median == 0 {
			continue
		}
		if c, ok := cpiMap[p.Month]; ok && c > 0 {
			baseCPI = c
			break
		}
	}
	if baseCPI == 0 {
		return a
	}

	for _, p := range trendPts {
		if p.Median == 0 {
			continue
		}
		c, ok := cpiMap[p.Month]
		if !ok || c == 0 {
			continue
		}
		a.Points = append(a.Points, CPIPoint{
			Month:    p.Month,
			Nominal:  p.Median,
			CPI:      c,
			Adjusted: float64(p.Median) / c * baseCPI,
		})
	}

	if len(a.Points) == 0 {
		return a
	}

	vals := make([]float64, len(a.Points))
	for i, p := range a.Points {
		vals[i] = p.Adjusted
	}
	a.Usual, a.Spread = meanSD(vals)
	a.Current = a.Points[len(a.Points)-1].Adjusted
	if a.Spread > 0 {
		a.Z = (a.Current - a.Usual) / a.Spread
	}
	a.Enough = len(a.Points) >= cpiMinMonths
	return a
}
