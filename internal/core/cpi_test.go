package core

import (
	"math"
	"testing"

	"github.com/freekrpark/jipwatch/internal/store"
)

func cpiPoints(start string, n int, cpiStart, cpiStep float64) ([]TrendPoint, []store.EcosPoint) {
	trend := make([]TrendPoint, n)
	ecos := make([]store.EcosPoint, n)
	for i := range n {
		m := addMonths(start, i)
		trend[i] = TrendPoint{Month: m, Median: 100000, Sales: 5, Radius: 3}
		ym := m[:4] + m[5:7]
		ecos[i] = store.EcosPoint{YM: ym, Value: cpiStart + float64(i)*cpiStep}
	}
	return trend, ecos
}

func TestCPIFlat(t *testing.T) {
	trend, cpiData := cpiPoints("2024-01", 24, 100, 0)
	a := cpiAnalysis(trend, cpiData)
	if !a.Enough || len(a.Points) != 24 {
		t.Fatalf("enough %v, points %d", a.Enough, len(a.Points))
	}
	if a.Z != 0 {
		t.Fatalf("constant price / constant CPI → z=0, got %.2f", a.Z)
	}
	for _, p := range a.Points {
		if p.Adjusted != float64(p.Nominal) {
			t.Fatalf("adjusted %f != nominal %d", p.Adjusted, p.Nominal)
		}
	}
}

func TestCPIPriceMatchesInflation(t *testing.T) {
	// Price and CPI both double → adjusted stays flat.
	trend := make([]TrendPoint, 24)
	cpiData := make([]store.EcosPoint, 24)
	for i := range 24 {
		m := addMonths("2024-01", i)
		factor := 1.0 + float64(i)/23.0
		trend[i] = TrendPoint{Month: m, Median: int(100000 * factor), Sales: 5, Radius: 3}
		cpiData[i] = store.EcosPoint{YM: m[:4] + m[5:7], Value: 100.0 * factor}
	}
	a := cpiAnalysis(trend, cpiData)
	if !a.Enough {
		t.Fatal("should have enough")
	}
	base := a.Points[0].Adjusted
	for _, p := range a.Points {
		if math.Abs(p.Adjusted-base)/base > 0.001 {
			t.Fatalf("month %s drifted: %.0f vs base %.0f", p.Month, p.Adjusted, base)
		}
	}
}

func TestCPIPriceOutpaces(t *testing.T) {
	// Price jumps 50% while CPI stays flat → Z > 1.
	trend := make([]TrendPoint, 24)
	cpiData := make([]store.EcosPoint, 24)
	for i := range 24 {
		m := addMonths("2024-01", i)
		price := 100000
		if i >= 18 {
			price = 150000
		}
		trend[i] = TrendPoint{Month: m, Median: price, Sales: 5, Radius: 3}
		cpiData[i] = store.EcosPoint{YM: m[:4] + m[5:7], Value: 100.0}
	}
	a := cpiAnalysis(trend, cpiData)
	if a.Z < 1 {
		t.Fatalf("price outpacing CPI → positive Z, got %.2f", a.Z)
	}
}

func TestCPINoData(t *testing.T) {
	trend := []TrendPoint{{Month: "2024-01", Median: 100000}}
	a := cpiAnalysis(trend, nil)
	if len(a.Points) != 0 || a.Enough {
		t.Fatalf("no CPI data should be empty: %+v", a)
	}
}

func TestCPINotEnough(t *testing.T) {
	trend, cpiData := cpiPoints("2024-01", 6, 100, 0)
	a := cpiAnalysis(trend, cpiData)
	if a.Enough {
		t.Fatal("6 months should not be enough")
	}
}
