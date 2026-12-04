// jipbot은 jipwatch 관심 단지의 실거래를 텔레그램으로 알려준다.
// 데스크톱 앱과 같은 DB(%AppData%\jipwatch\jipwatch.db)를 쓴다. 관심 단지와 API 키는 앱에서 정한다.
//
//	go run ./cmd/jipbot
//
// 하는 일
//
//	매일 07:30   관심 단지 받기 → 새 거래 🏠, 이상 거래 ⚠️(추세선 ±10%), 해제 ❌
//	월요일 08:00 지난주 요약
//	1일 08:00    지난달 요약
//	(그 시각에 PC가 꺼져 있었으면 켜진 뒤 바로 한다)
//
// 명령: /sync 지금 받기, /week 주간 요약, /month 월간 요약, /list 관심 단지, /help
//
// 환경변수 (tradebot과 다른 봇을 쓴다)
//
//	JIPWATCH_TELEGRAM_TOKEN, JIPWATCH_TELEGRAM_CHAT
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"time"

	"github.com/freekrpark/jipwatch/internal/core"
	"github.com/freekrpark/jipwatch/internal/runlog"
	"github.com/freekrpark/jipwatch/internal/store"
	"github.com/freekrpark/jipwatch/internal/telegram"
)

var kst = time.FixedZone("KST", 9*3600)

func main() {
	logPath := flag.String("log", "", "출력을 이 파일에 쓴다 (창 없이 실행할 때)")
	once := flag.Bool("once", false, "할 일만 한 번 하고 끝낸다 (명령은 받지 않는다)")
	flag.Parse()
	if err := runlog.Setup(*logPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	path, err := core.DBPath()
	if err != nil {
		log.Fatal(err)
	}
	st, err := store.Open(ctx, path)
	if err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	b := &bot{app: core.NewApp(st), out: telegram.FromEnv("JIPWATCH")}
	if _, ok := b.out.(telegram.Console); ok {
		log.Print("텔레그램 환경변수가 없어서 화면에 출력한다 (JIPWATCH_TELEGRAM_TOKEN, JIPWATCH_TELEGRAM_CHAT)")
	}
	log.Printf("jipbot 시작 (DB %s)", path)

	b.runDue(ctx)
	if *once {
		return
	}
	go b.listen(ctx)

	tick := time.NewTicker(time.Minute)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Print("jipbot 종료")
			return
		case <-tick.C:
			b.runDue(ctx)
		}
	}
}

type bot struct {
	app *core.App
	out telegram.Notifier
}

// runDue는 정해진 시각이 지난 작업을 한다. 작업이 실패하면 표시를 남기지 않아서 1분 뒤 다시 한다.
// 단, 받기 실패는 알림이 넘치지 않게 그날은 한 번만 알린다.
func (b *bot) runDue(ctx context.Context) {
	now := time.Now().In(kst)
	last := map[string]string{}
	for _, job := range []string{jobSync, jobWeekly, jobMonthly} {
		v, err := b.app.BotState(job)
		if err != nil {
			log.Printf("상태 읽기 실패: %v", err)
			return
		}
		last[job] = v
	}
	for _, job := range dueJobs(now, last) {
		var key string
		var err error
		switch job {
		case jobSync:
			key, err = dayKey(now), b.sync(ctx, false)
		case jobWeekly:
			from, to := lastWeek(now)
			key, err = weekKey(now), b.digest(ctx, "주간 요약", from, to)
		case jobMonthly:
			from, to := lastMonth(now)
			key, err = monthKey(now), b.digest(ctx, "월간 요약", from, to)
		}
		if err != nil {
			log.Printf("%s 실패: %v", job, err)
			if job == jobSync && b.failedOnce(dayKey(now)) {
				continue
			}
			b.send(ctx, fmt.Sprintf("jipwatch %s 실패: %v\n1분 뒤 다시 한다.", job, err))
			continue
		}
		if err := b.app.SetBotState(job, key); err != nil {
			log.Printf("상태 저장 실패: %v", err)
		}
	}
}

// failedOnce는 오늘 이미 받기 실패를 알렸으면 true다. 처음이면 표시하고 false.
func (b *bot) failedOnce(day string) bool {
	if v, _ := b.app.BotState("sync_failed"); v == day {
		return true
	}
	_ = b.app.SetBotState("sync_failed", day)
	return false
}

// sync는 관심 단지를 받고 알린다. manual이면 바뀐 게 없어도 결과를 말한다.
func (b *bot) sync(ctx context.Context, manual bool) error {
	r, alerts, err := b.app.SyncAlerts()
	if err != nil {
		return err
	}
	log.Printf("받기: %d개월, 새 거래 %d, 해제 %d, 관심 단지 알림 %d", r.Months, r.Added, r.NewlyCanceled, len(alerts))
	var notes []string
	if r.Error != "" {
		notes = append(notes, "일부 실패: "+r.Error)
	}
	if text := core.AlertsText(alerts, time.Now()); text != "" {
		b.send(ctx, text+withNotes(notes))
		return nil
	}
	if manual || len(notes) > 0 {
		b.send(ctx, fmt.Sprintf("받기 끝: %d개월 확인, 관심 단지에 새 거래나 해제 없음.", r.Months)+withNotes(notes))
	}
	return nil
}

func withNotes(notes []string) string {
	if len(notes) == 0 {
		return ""
	}
	return "\n\n" + strings.Join(notes, "\n")
}

func (b *bot) digest(ctx context.Context, title string, from, to time.Time) error {
	ds, err := b.app.Digests(from)
	if err != nil {
		return err
	}
	if len(ds) == 0 {
		log.Printf("%s: 관심 단지가 없다", title)
		return nil
	}
	b.send(ctx, core.DigestText(title, from, to, ds))
	return nil
}

func (b *bot) send(ctx context.Context, text string) {
	if err := b.out.Send(ctx, text); err != nil {
		log.Printf("보내기 실패: %v", err)
	}
}

// ---- 명령 ----

// listen은 텔레그램 명령을 받는다. 설정한 채팅에서 온 글만 받는다.
func (b *bot) listen(ctx context.Context) {
	tg, ok := b.out.(*telegram.Telegram)
	if !ok {
		return
	}
	chat, err := strconv.ParseInt(tg.ChatID, 10, 64)
	if err != nil {
		log.Printf("JIPWATCH_TELEGRAM_CHAT이 숫자가 아니다: %q", tg.ChatID)
		return
	}
	var offset int64
	for ctx.Err() == nil {
		msgs, err := tg.Updates(ctx, offset, 50*time.Second)
		if err != nil {
			if !errors.Is(ctx.Err(), context.Canceled) {
				log.Print(err)
				sleep(ctx, 10*time.Second)
			}
			continue
		}
		for _, m := range msgs {
			offset = m.UpdateID + 1
			if m.ChatID != chat {
				log.Printf("다른 채팅(%d)에서 온 글은 무시", m.ChatID)
				continue
			}
			b.command(ctx, strings.TrimSpace(m.Text))
		}
	}
}

func (b *bot) command(ctx context.Context, text string) {
	cmd, _, _ := strings.Cut(text, " ")
	cmd, _, _ = strings.Cut(cmd, "@") // 그룹 채팅의 /sync@봇이름
	now := time.Now().In(kst)
	var err error
	switch strings.ToLower(cmd) {
	case "/sync", "받기":
		b.send(ctx, "받는 중… (관심 단지가 많으면 몇 분 걸린다)")
		err = b.sync(ctx, true)
	case "/week", "주간":
		err = b.digest(ctx, "최근 7일 요약", now.AddDate(0, 0, -7), now)
	case "/month", "월간":
		err = b.digest(ctx, "최근 30일 요약", now.AddDate(0, 0, -30), now)
	case "/list", "목록":
		err = b.list(ctx)
	default:
		b.send(ctx, helpText)
	}
	if err != nil {
		b.send(ctx, "실패: "+err.Error())
	}
}

const helpText = `jipwatch 봇
/sync  지금 관심 단지 받기
/week  최근 7일 요약
/month 최근 30일 요약
/list  관심 단지 목록

관심 단지 추가·삭제와 API 키는 데스크톱 앱에서 한다.`

func (b *bot) list(ctx context.Context) error {
	items, err := b.app.Watchlist()
	if err != nil {
		return err
	}
	if len(items) == 0 {
		b.send(ctx, "관심 단지가 없다. 데스크톱 앱에서 추가해 줘.")
		return nil
	}
	var s strings.Builder
	fmt.Fprintf(&s, "관심 단지 %d곳\n", len(items))
	for _, w := range items {
		fmt.Fprintf(&s, "\n■ %s (%s) 저장된 거래 %d건", w.AptNm, w.UmdNm, w.Sales)
		if w.Latest != nil {
			fmt.Fprintf(&s, "\n  최근 %s %.0f㎡ %d층 %s", w.Latest.Date, w.Latest.Area, w.Latest.Floor, core.Eok(w.Latest.Price))
		}
	}
	b.send(ctx, s.String())
	return nil
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
