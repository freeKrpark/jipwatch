// Package telegram은 텔레그램 봇으로 메시지를 보내고 받는다.
package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Notifier는 글 한 덩어리를 보내는 곳이다. 콘솔이든 텔레그램이든 같다.
type Notifier interface {
	Send(ctx context.Context, text string) error
}

// Console은 화면에 찍기만 한다. 텔레그램 설정이 없을 때 쓴다.
type Console struct{}

func (Console) Send(_ context.Context, text string) error {
	fmt.Println(text)
	return nil
}

// Telegram은 텔레그램 봇으로 메시지를 보낸다.
type Telegram struct {
	Token  string
	ChatID string
	HTTP   *http.Client
	API    string // 테스트에서 바꾸기 위해. 기본 https://api.telegram.org
}

// FromEnv는 환경변수 PREFIX_TELEGRAM_TOKEN, PREFIX_TELEGRAM_CHAT으로 만든다 (예: prefix "JIPWATCH").
// 토큰은 코드나 설정 파일에 넣지 않는다 (git에 올라가면 누구나 봇을 쓸 수 있다).
// 둘 중 하나라도 없으면 Console로 대신한다.
func FromEnv(prefix string) Notifier {
	token := os.Getenv(prefix + "_TELEGRAM_TOKEN")
	chat := os.Getenv(prefix + "_TELEGRAM_CHAT")
	if token == "" || chat == "" {
		return Console{}
	}
	return &Telegram{Token: token, ChatID: chat}
}

// 텔레그램 메시지 한 건의 최대 길이
const telegramLimit = 4096

func (t *Telegram) Send(ctx context.Context, text string) error {
	for _, part := range split(text, telegramLimit) {
		if err := t.sendOne(ctx, part); err != nil {
			return err
		}
	}
	return nil
}

func (t *Telegram) sendOne(ctx context.Context, text string) error {
	api := t.API
	if api == "" {
		api = "https://api.telegram.org"
	}
	client := t.HTTP
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	// parse_mode를 쓰지 않는다: 리포트의 [ ] * _ 같은 글자가 서식으로 오해받지 않게 그대로 보낸다
	body, _ := json.Marshal(map[string]any{
		"chat_id":                  t.ChatID,
		"text":                     text,
		"disable_web_page_preview": true,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, api+"/bot"+t.Token+"/sendMessage", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		// 오류 메시지에 토큰이 들어간 주소가 찍히지 않게 감춘다
		return errors.New("텔레그램 전송 실패: " + strings.ReplaceAll(err.Error(), t.Token, "***"))
	}
	defer resp.Body.Close()
	var r struct {
		OK          bool   `json:"ok"`
		Description string `json:"description"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if resp.StatusCode != http.StatusOK || !r.OK {
		return fmt.Errorf("텔레그램 전송 실패: HTTP %d %s", resp.StatusCode, r.Description)
	}
	return nil
}

// split은 긴 글을 줄 단위로 끊어서 limit 이하 조각으로 나눈다.
func split(text string, limit int) []string {
	if len([]rune(text)) <= limit {
		return []string{text}
	}
	var parts []string
	var cur strings.Builder
	n := 0
	for _, line := range strings.SplitAfter(text, "\n") {
		l := len([]rune(line))
		if n+l > limit && n > 0 {
			parts = append(parts, cur.String())
			cur.Reset()
			n = 0
		}
		cur.WriteString(line)
		n += l
	}
	if n > 0 {
		parts = append(parts, cur.String())
	}
	return parts
}

// ---- 받기 ----

// Message는 텔레그램에서 받은 글 한 건이다.
type Message struct {
	UpdateID int64
	ChatID   int64
	Text     string
}

type updatesResponse struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Result      []struct {
		UpdateID int64 `json:"update_id"`
		Message  *struct {
			Chat struct {
				ID int64 `json:"id"`
			} `json:"chat"`
			Text string `json:"text"`
		} `json:"message"`
	} `json:"result"`
}

// Updates는 offset 이후의 새 메시지를 기다렸다 받는다 (롱 폴링).
// 다음 호출에는 마지막 UpdateID+1을 offset으로 넘긴다. 그래야 같은 메시지를 두 번 받지 않는다.
func (t *Telegram) Updates(ctx context.Context, offset int64, wait time.Duration) ([]Message, error) {
	api := t.API
	if api == "" {
		api = "https://api.telegram.org"
	}
	client := t.HTTP
	if client == nil {
		client = &http.Client{Timeout: wait + 15*time.Second}
	}
	u := fmt.Sprintf("%s/bot%s/getUpdates?offset=%d&timeout=%d&allowed_updates=%%5B%%22message%%22%%5D",
		api, t.Token, offset, int(wait.Seconds()))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New("텔레그램 수신 실패: " + strings.ReplaceAll(err.Error(), t.Token, "***"))
	}
	defer resp.Body.Close()
	var r updatesResponse
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, fmt.Errorf("텔레그램 수신 응답 해석 실패: %w", err)
	}
	if !r.OK {
		return nil, fmt.Errorf("텔레그램 수신 실패: %s", r.Description)
	}
	var out []Message
	for _, u := range r.Result {
		m := Message{UpdateID: u.UpdateID}
		if u.Message != nil {
			m.ChatID = u.Message.Chat.ID
			m.Text = u.Message.Text
		}
		out = append(out, m) // 글이 없는 업데이트도 offset을 넘기려면 돌려줘야 한다
	}
	return out, nil
}
