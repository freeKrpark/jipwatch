package main

import "time"

// 봇이 하는 정기 작업. 마지막으로 한 날을 저장소에 남겨서 재시작해도 두 번 하지 않는다.
const (
	jobSync    = "sync"    // 매일: 관심 단지 받기 → 새 거래·해제·이상 거래 알림
	jobWeekly  = "weekly"  // 매주 월요일: 지난주 요약
	jobMonthly = "monthly" // 매월 1일: 지난달 요약
)

const (
	syncAt   = 7*60 + 30 // 07:30
	digestAt = 8 * 60    // 08:00
)

// dueJobs는 지금 해야 할 작업이다. 정한 시각이 "지났는데 아직 안 했으면" 한다.
// 그래서 그 시각에 PC가 꺼져 있었어도 켜지면 바로 한다. 받기가 요약보다 먼저다.
// last는 작업별로 마지막에 한 표시(sync: 날짜, weekly: 그 주 월요일, monthly: 그 달)다.
func dueJobs(now time.Time, last map[string]string) []string {
	minutes := now.Hour()*60 + now.Minute()
	var jobs []string
	if minutes >= syncAt && last[jobSync] != dayKey(now) {
		jobs = append(jobs, jobSync)
	}
	if minutes >= digestAt || now.Weekday() != time.Monday {
		// 월요일 08:00 이후, 또는 그 주의 화~일요일에 아직 안 했으면
		if last[jobWeekly] != weekKey(now) && !(now.Weekday() == time.Monday && minutes < digestAt) {
			jobs = append(jobs, jobWeekly)
		}
	}
	if (now.Day() > 1 || minutes >= digestAt) && last[jobMonthly] != monthKey(now) {
		jobs = append(jobs, jobMonthly)
	}
	return jobs
}

func dayKey(t time.Time) string { return t.Format("2006-01-02") }

// weekKey는 그 주 월요일 날짜다.
func weekKey(t time.Time) string { return dayKey(mondayOf(t)) }

func monthKey(t time.Time) string { return t.Format("2006-01") }

func mondayOf(t time.Time) time.Time {
	back := (int(t.Weekday()) + 6) % 7 // 월=0 … 일=6
	y, m, d := t.AddDate(0, 0, -back).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// lastWeek은 지난주 월요일 ~ 일요일이다.
func lastWeek(now time.Time) (from, to time.Time) {
	mon := mondayOf(now)
	return mon.AddDate(0, 0, -7), mon.AddDate(0, 0, -1)
}

// lastMonth는 지난달 1일 ~ 말일이다.
func lastMonth(now time.Time) (from, to time.Time) {
	first := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	return first.AddDate(0, -1, 0), first.AddDate(0, 0, -1)
}
