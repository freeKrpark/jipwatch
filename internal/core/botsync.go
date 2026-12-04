package core

import (
	"time"

	"github.com/freekrpark/jipwatch/internal/molit"
	"github.com/freekrpark/jipwatch/internal/store"
)

// SyncAlerts는 SyncWatched처럼 관심 단지의 구를 받되, 그중 관심 단지에 생긴
// 새 거래와 해제된 거래를 알림으로 돌려준다. 봇이 쓴다.
func (a *App) SyncAlerts() (SyncResult, []TradeAlert, error) {
	var added, canceled []molit.Trade
	r, err := a.syncWatched(func(ch store.Change) {
		added = append(added, ch.Added...)
		canceled = append(canceled, ch.Canceled...)
	})
	if err != nil {
		return r, nil, err
	}

	list, err := a.store.Watchlist(a.ctx)
	if err != nil {
		return r, nil, err
	}
	watched := map[string]bool{}
	history := map[string][]molit.Trade{}
	for _, w := range list {
		watched[w.AptSeq] = true
	}
	for _, t := range append(append([]molit.Trade{}, added...), canceled...) {
		if !watched[t.AptSeq] || history[t.AptSeq] != nil {
			continue
		}
		h, err := a.store.ComplexHistory(a.ctx, t.SggCd, t.AptSeq)
		if err != nil {
			return r, nil, err
		}
		history[t.AptSeq] = h
	}

	alerts := tradeAlerts(AlertNew, added, watched, history)
	alerts = append(alerts, tradeAlerts(AlertCanceled, canceled, watched, history)...)
	return r, alerts, nil
}

// Digests는 관심 단지마다 가장 많이 거래된 평형으로 요약을 만든다.
// since 이후(포함) 계약된 정상 거래를 기간 거래로 센다.
func (a *App) Digests(since time.Time) ([]Digest, error) {
	list, err := a.store.Watchlist(a.ctx)
	if err != nil {
		return nil, err
	}
	var out []Digest
	for _, w := range list {
		an, err := a.ComplexAnalysis(w.SggCd, w.AptSeq, 0) // 0: 가장 많이 거래된 평형
		if err != nil {
			return nil, err
		}
		out = append(out, digestOf(w.AptNm, an, since.Format("2006-01-02")))
	}
	return out, nil
}

// BotState와 SetBotState는 봇이 마지막으로 무엇을 언제 했는지 남긴다 (재시작해도 두 번 보내지 않게).
func (a *App) BotState(key string) (string, error) {
	return a.store.Setting(a.ctx, "bot."+key)
}

func (a *App) SetBotState(key, value string) error {
	return a.store.SetSetting(a.ctx, "bot."+key, value)
}
