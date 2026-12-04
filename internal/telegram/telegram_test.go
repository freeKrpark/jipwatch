package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTelegram_Send(t *testing.T) {
	var got map[string]any
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	tg := &Telegram{Token: "123:ABC", ChatID: "42", API: srv.URL}
	if err := tg.Send(context.Background(), "■ 오늘 할 일 [1차]"); err != nil {
		t.Fatal(err)
	}
	if path != "/bot123:ABC/sendMessage" {
		t.Errorf("경로: %s", path)
	}
	if got["chat_id"] != "42" || got["text"] != "■ 오늘 할 일 [1차]" {
		t.Errorf("본문: %v", got)
	}
	if _, ok := got["parse_mode"]; ok {
		t.Error("parse_mode를 쓰지 않는다")
	}
}

func TestTelegram_ErrorHidesToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"ok":false,"description":"Unauthorized"}`))
	}))
	defer srv.Close()

	tg := &Telegram{Token: "SECRET", ChatID: "42", API: srv.URL}
	err := tg.Send(context.Background(), "x")
	if err == nil || !strings.Contains(err.Error(), "Unauthorized") || strings.Contains(err.Error(), "SECRET") {
		t.Fatalf("오류는 알리되 토큰은 감춘다: %v", err)
	}
}

func TestSplit(t *testing.T) {
	text := strings.Repeat("가나다라마바사\n", 1000) // 8,000자
	parts := split(text, 4096)
	if len(parts) != 2 {
		t.Fatalf("두 조각: got %d", len(parts))
	}
	if strings.Join(parts, "") != text {
		t.Error("나눴다 합치면 원문과 같아야 한다")
	}
	for _, p := range parts {
		if len([]rune(p)) > 4096 {
			t.Errorf("조각이 너무 길다: %d", len([]rune(p)))
		}
	}
}

func TestFromEnv_FallsBackToConsole(t *testing.T) {
	t.Setenv("JIPWATCH_TELEGRAM_TOKEN", "")
	t.Setenv("JIPWATCH_TELEGRAM_CHAT", "")
	if _, ok := FromEnv("JIPWATCH").(Console); !ok {
		t.Error("설정이 없으면 콘솔")
	}
}

func TestTelegram_Updates(t *testing.T) {
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		_, _ = w.Write([]byte(`{"ok":true,"result":[
		  {"update_id":10,"message":{"chat":{"id":1126990639},"text":"122630 31주 63665에 샀어"}},
		  {"update_id":11}
		]}`))
	}))
	defer srv.Close()

	tg := &Telegram{Token: "T", ChatID: "1126990639", API: srv.URL}
	msgs, err := tg.Updates(context.Background(), 10, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(query, "offset=10") {
		t.Errorf("offset을 넘긴다: %s", query)
	}
	if len(msgs) != 2 || msgs[0].ChatID != 1126990639 || msgs[0].Text != "122630 31주 63665에 샀어" || msgs[1].UpdateID != 11 {
		t.Errorf("받은 메시지: %+v", msgs)
	}
}
