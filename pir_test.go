package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/freekrpark/jipwatch/internal/store"
)

func TestPIRFlat(t *testing.T) {
	// 50,000만원 apartment, 5,000,000원/month income → annual 6,000만원 → PIR ≈ 8.33
	trend := make([]TrendPoint, 24)
	income := make([]store.EcosPoint, 8) // 8 quarters
	for i := range 24 {
		trend[i] = TrendPoint{Month: addMonths("2024-01", i), Median: 50000, Sales: 5, Radius: 3}
	}
	for i := range 8 {
		y := 2024 + i/4
		q := i%4 + 1
		income[i] = store.EcosPoint{YM: ymQ(y, q), Value: 5000000} // 원 unit
	}
	a := pirAnalysis(trend, income)
	if !a.Enough {
		t.Fatal("expected enough")
	}
	want := 50000.0 / 6000.0 // ≈ 8.333
	if math.Abs(a.Current-want) > 0.01 {
		t.Fatalf("PIR = %f, want %f", a.Current, want)
	}
	// Floating-point: identical inputs may produce a tiny spread from
	// accumulation rounding, making Z = ±1. Check spread is negligible.
	if a.Spread > 0.001 {
		t.Fatalf("spread should be ~0, got %f", a.Spread)
	}
}

func TestPIRRising(t *testing.T) {
	// Price doubles while income stays same → PIR doubles → Z > 0.
	trend := make([]TrendPoint, 24)
	income := make([]store.EcosPoint, 8)
	for i := range 24 {
		price := 50000
		if i >= 18 {
			price = 100000
		}
		trend[i] = TrendPoint{Month: addMonths("2024-01", i), Median: price, Sales: 5, Radius: 3}
	}
	for i := range 8 {
		y := 2024 + i/4
		q := i%4 + 1
		income[i] = store.EcosPoint{YM: ymQ(y, q), Value: 5000000} // 원 unit
	}
	a := pirAnalysis(trend, income)
	if a.Z < 1 {
		t.Fatalf("price jump → positive Z, got %.2f", a.Z)
	}
}

func TestPIRNoData(t *testing.T) {
	trend := []TrendPoint{{Month: "2024-01", Median: 50000}}
	a := pirAnalysis(trend, nil)
	if len(a.Points) != 0 || a.Enough {
		t.Fatalf("no income data: %+v", a)
	}
}

func TestPIRNotEnough(t *testing.T) {
	trend := make([]TrendPoint, 6)
	income := make([]store.EcosPoint, 2)
	for i := range 6 {
		trend[i] = TrendPoint{Month: addMonths("2024-01", i), Median: 50000, Sales: 5, Radius: 3}
	}
	income[0] = store.EcosPoint{YM: "2024Q1", Value: 5000000}
	income[1] = store.EcosPoint{YM: "2024Q2", Value: 5000000}
	a := pirAnalysis(trend, income)
	if a.Enough {
		t.Fatal("6 months should not be enough")
	}
}

func TestQuarterToMonthly(t *testing.T) {
	data := []store.EcosPoint{
		{YM: "2024Q1", Value: 100},
		{YM: "2024Q2", Value: 200},
	}
	monthly := quarterToMonthly(data)
	if len(monthly) != 6 {
		t.Fatalf("got %d months, want 6", len(monthly))
	}
	if monthly[0].YM != "202401" || monthly[0].Value != 100 {
		t.Fatalf("first: %+v", monthly[0])
	}
	if monthly[3].YM != "202404" || monthly[3].Value != 200 {
		t.Fatalf("fourth: %+v", monthly[3])
	}
}

func ymQ(year, quarter int) string {
	return fmt.Sprintf("%dQ%d", year, quarter)
}
