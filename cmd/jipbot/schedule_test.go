package main

import (
	"slices"
	"testing"
	"time"
)

var kstTest = time.FixedZone("KST", 9*3600)

func at(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, kstTest)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDueJobs(t *testing.T) {
	// 2026-12-07은 월요일
	done := func(now time.Time) map[string]string {
		return map[string]string{jobSync: dayKey(now), jobWeekly: weekKey(now), jobMonthly: monthKey(now)}
	}
	cases := []struct {
		name string
		now  string
		last map[string]string
		want []string
	}{
		{"07:29는 아직", "2026-12-08 07:29", done(at("2026-12-07 12:00")), nil},
		{"07:30 받기", "2026-12-08 07:30", done(at("2026-12-07 12:00")), []string{jobSync}},
		{"오늘 이미 받음", "2026-12-08 09:00", done(at("2026-12-08 09:00")), nil},
		{"월요일 07:30은 받기만", "2026-12-07 07:30", done(at("2026-12-06 12:00")), []string{jobSync}},
		{"월요일 08:00 주간 요약", "2026-12-07 08:00", map[string]string{jobSync: "2026-12-07", jobWeekly: "2026-11-30", jobMonthly: "2026-12"}, []string{jobWeekly}},
		{"월요일에 꺼져 있었으면 화요일에", "2026-12-08 10:00", map[string]string{jobSync: "2026-12-05", jobWeekly: "2026-11-30", jobMonthly: "2026-12"}, []string{jobSync, jobWeekly}},
		{"1일 07:59는 받기만", "2027-01-01 07:59", map[string]string{jobSync: "2026-12-31", jobWeekly: "2026-12-28", jobMonthly: "2026-12"}, []string{jobSync}},
		{"1일 08:00 월간 요약", "2027-01-01 08:00", map[string]string{jobSync: "2027-01-01", jobWeekly: "2026-12-28", jobMonthly: "2026-12"}, []string{jobMonthly}},
		{"처음 켰을 때 전부", "2026-12-09 12:00", map[string]string{}, []string{jobSync, jobWeekly, jobMonthly}},
	}
	for _, c := range cases {
		if got := dueJobs(at(c.now), c.last); !slices.Equal(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestPeriods(t *testing.T) {
	from, to := lastWeek(at("2026-12-09 10:00")) // 수요일
	if dayKey(from) != "2026-11-30" || dayKey(to) != "2026-12-06" {
		t.Errorf("지난주: %s ~ %s", dayKey(from), dayKey(to))
	}
	from, to = lastMonth(at("2027-01-01 08:00"))
	if dayKey(from) != "2026-12-01" || dayKey(to) != "2026-12-31" {
		t.Errorf("지난달: %s ~ %s", dayKey(from), dayKey(to))
	}
}
