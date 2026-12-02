package main

import (
	"fmt"
	"math"
	"testing"

	"github.com/freekrpark/jipwatch/internal/store"
)

func TestGoldFlat(t *testing.T) {
	// Same apartment price and gold price every month → grams stays flat → Z ≈ 0.
	trend := make([]TrendPoint, 24)
	gold := make([]store.EcosPoint, 24)
	for i := range trend {
		m := 201601 + i
		if i >= 12 {
			m = 201701 + i - 12
		}
		ym := ymStr(m)
		trend[i] = TrendPoint{Month: ym[:4] + "-" + ym[4:], Median: 100000}
		gold[i] = store.EcosPoint{YM: ym, Value: 80000} // 80,000 원/g
	}
	a := goldAnalysis(trend, gold)
	if !a.Enough {
		t.Fatal("expected Enough")
	}
	// All grams values identical → Z = 0
	if math.Abs(a.Z) > 0.01 {
		t.Fatalf("Z = %f, want ~0", a.Z)
	}
	// 100000만원 = 10억원 = 1,000,000,000원 / 80000원/g = 12,500g
	if math.Abs(a.Points[0].Grams-12500) > 0.01 {
		t.Fatalf("grams = %f, want 12500", a.Points[0].Grams)
	}
	if a.Unit != "kg" {
		t.Fatalf("unit = %q, want kg", a.Unit)
	}
}

func TestGoldRising(t *testing.T) {
	// Gold price doubles but apartment stays same → grams halves → Z < 0.
	trend := make([]TrendPoint, 24)
	gold := make([]store.EcosPoint, 24)
	for i := range trend {
		m := 201601 + i
		if i >= 12 {
			m = 201701 + i - 12
		}
		ym := ymStr(m)
		trend[i] = TrendPoint{Month: ym[:4] + "-" + ym[4:], Median: 100000}
		// Gold goes from 80000 to 160000 linearly.
		gold[i] = store.EcosPoint{YM: ym, Value: 80000 + float64(i)*80000/23}
	}
	a := goldAnalysis(trend, gold)
	// Grams should decrease over time, so current < usual → Z < 0.
	if a.Z >= 0 {
		t.Fatalf("Z = %f, want < 0 (gold got expensive)", a.Z)
	}
}

func TestGoldNoData(t *testing.T) {
	trend := []TrendPoint{{Month: "2016-01", Median: 100000}}
	a := goldAnalysis(trend, nil)
	if len(a.Points) != 0 {
		t.Fatalf("expected no points, got %d", len(a.Points))
	}
}

func TestGoldNotEnough(t *testing.T) {
	trend := make([]TrendPoint, 6)
	gold := make([]store.EcosPoint, 6)
	for i := range trend {
		ym := ymStr(201601 + i)
		trend[i] = TrendPoint{Month: ym[:4] + "-" + ym[4:], Median: 100000}
		gold[i] = store.EcosPoint{YM: ym, Value: 80000}
	}
	a := goldAnalysis(trend, gold)
	if a.Enough {
		t.Fatal("expected not enough months")
	}
}

func TestDailyToMonthly(t *testing.T) {
	daily := []store.EcosPoint{
		{YM: "20160101", Value: 100},
		{YM: "20160115", Value: 200},
		{YM: "20160201", Value: 300},
	}
	monthly := dailyToMonthly(daily)
	if len(monthly) != 2 {
		t.Fatalf("got %d months, want 2", len(monthly))
	}
	if monthly[0].YM != "201601" || monthly[0].Value != 150 {
		t.Fatalf("201601: %+v", monthly[0])
	}
	if monthly[1].YM != "201602" || monthly[1].Value != 300 {
		t.Fatalf("201602: %+v", monthly[1])
	}
}

func ymStr(ym int) string {
	y := ym / 100
	m := ym % 100
	if m > 12 {
		y++
		m -= 12
	}
	return fmt.Sprintf("%04d%02d", y, m)
}
