package main

import (
	"sort"

	"github.com/freekrpark/jipwatch/internal/store"
)

const goldMinMonths = 12

// GoldPoint is one month of gold-adjusted apartment price.
type GoldPoint struct {
	Month   string  `json:"month"`
	Nominal int     `json:"nominal"` // apartment price (만원)
	GoldG   float64 `json:"goldG"`   // gold price (원/g or USD/oz, raw from ECOS)
	Grams   float64 `json:"grams"`   // apartment price in grams of gold
}

// GoldAnalysis compares the apartment price in gold terms over time.
type GoldAnalysis struct {
	Points  []GoldPoint `json:"points"`
	Usual   float64     `json:"usual"`
	Spread  float64     `json:"spread"`
	Current float64     `json:"current"`
	Z       float64     `json:"z"`
	Enough  bool        `json:"enough"`
	Unit    string      `json:"unit"` // display unit: "g" or "kg"
}

// goldAnalysis converts apartment prices to grams of gold.
// goldData values are in KRW/g. trendPts median is in 만원.
func goldAnalysis(trendPts []TrendPoint, goldData []store.EcosPoint) GoldAnalysis {
	a := GoldAnalysis{Points: []GoldPoint{}}

	goldMap := make(map[string]float64, len(goldData))
	for _, p := range goldData {
		if len(p.YM) == 6 {
			goldMap[p.YM[:4]+"-"+p.YM[4:]] = p.Value
		}
	}
	if len(goldMap) == 0 {
		return a
	}

	for _, p := range trendPts {
		if p.Median == 0 {
			continue
		}
		g, ok := goldMap[p.Month]
		if !ok || g <= 0 {
			continue
		}
		// Median is 만원; convert to 원: *10000. Gold is 원/g.
		grams := float64(p.Median) * 10000 / g
		a.Points = append(a.Points, GoldPoint{
			Month:   p.Month,
			Nominal: p.Median,
			GoldG:   g,
			Grams:   grams,
		})
	}

	if len(a.Points) == 0 {
		return a
	}

	vals := make([]float64, len(a.Points))
	for i, p := range a.Points {
		vals[i] = p.Grams
	}
	a.Usual, a.Spread = meanSD(vals)
	a.Current = a.Points[len(a.Points)-1].Grams
	if a.Spread > 0 {
		a.Z = (a.Current - a.Usual) / a.Spread
	}
	a.Enough = len(a.Points) >= goldMinMonths

	// Pick a readable display unit.
	if a.Current >= 1000 {
		a.Unit = "kg"
	} else {
		a.Unit = "g"
	}
	return a
}

// dailyToMonthly averages daily ECOS rows into monthly EcosPoints.
func dailyToMonthly(daily []store.EcosPoint) []store.EcosPoint {
	type acc struct {
		sum   float64
		count int
	}
	byMonth := map[string]*acc{}
	for _, p := range daily {
		var ym string
		if len(p.YM) == 8 { // YYYYMMDD
			ym = p.YM[:6]
		} else if len(p.YM) == 6 { // already YYYYMM
			ym = p.YM
		} else {
			continue
		}
		a, ok := byMonth[ym]
		if !ok {
			a = &acc{}
			byMonth[ym] = a
		}
		a.sum += p.Value
		a.count++
	}
	points := make([]store.EcosPoint, 0, len(byMonth))
	for ym, a := range byMonth {
		points = append(points, store.EcosPoint{YM: ym, Value: a.sum / float64(a.count)})
	}
	sort.Slice(points, func(i, j int) bool { return points[i].YM < points[j].YM })
	return points
}
