package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/model/openaimodel"
	"google.golang.org/adk/v2/runner"
	"google.golang.org/adk/v2/session"
	"google.golang.org/genai"

	"github.com/freekrpark/jipwatch/internal/assistant"
	"github.com/freekrpark/jipwatch/internal/desk"
)

// chat은 명령(/sync 등)이 아닌 말을 LLM 에이전트에게 넘긴다.
type chat struct {
	r     *runner.Runner
	reset int // /reset 할 때마다 늘려서 새 대화를 연다
}

// env는 JIPWATCH_LLM_*을 먼저 보고, 없으면 tradebot의 TRADEBOT_LLM_*을 쓴다 (같은 서버).
func env(name string) string {
	if v := os.Getenv("JIPWATCH_LLM_" + name); v != "" {
		return v
	}
	return os.Getenv("TRADEBOT_LLM_" + name)
}

// newChat은 LLM 환경변수가 없으면 nil이다 (그러면 봇은 명령과 알림만 한다).
func newChat(ctx context.Context, d *desk.Desk) (*chat, error) {
	baseURL, modelName := env("BASE_URL"), env("MODEL")
	if baseURL == "" || modelName == "" {
		log.Print("LLM 환경변수(JIPWATCH_LLM_BASE_URL/MODEL 또는 TRADEBOT_LLM_BASE_URL/MODEL)가 없어서 대화는 끈다")
		return nil, nil
	}
	// Git Bash는 "/"로 시작하는 환경변수를 Windows 경로로 바꿔서 넘긴다 (/model/x → C:/Program Files/Git/model/x)
	if strings.Contains(modelName, ":/") || strings.Contains(modelName, `:\`) {
		return nil, fmt.Errorf("모델 이름이 Windows 경로로 바뀌었다: %q\n"+
			"Git Bash에서 export MSYS2_ENV_CONV_EXCL='TRADEBOT_LLM_MODEL;JIPWATCH_LLM_MODEL' 을 하고 다시 실행한다", modelName)
	}
	log.Printf("LLM 서버 %s, 모델 %q", baseURL, modelName)
	m, err := openaimodel.NewModel(ctx, modelName, &openaimodel.ClientConfig{
		APIKey:     env("API_KEY"),
		BaseURL:    baseURL,
		API:        openaimodel.APIChatCompletions, // vLLM은 /v1/chat/completions
		HTTPClient: &http.Client{Transport: logFailures{http.DefaultTransport}, Timeout: 2 * time.Minute},
	})
	if err != nil {
		return nil, fmt.Errorf("모델: %w", err)
	}
	a, err := assistant.New(m, d)
	if err != nil {
		return nil, fmt.Errorf("에이전트: %w", err)
	}
	r, err := runner.New(runner.Config{
		AppName:           "jipwatch",
		Agent:             a,
		SessionService:    session.InMemoryService(),
		AutoCreateSession: true,
	})
	if err != nil {
		return nil, fmt.Errorf("runner: %w", err)
	}
	return &chat{r: r}, nil
}

// sessionID: 날짜마다 새 대화.
func (c *chat) sessionID() string {
	return fmt.Sprintf("%s-%d", time.Now().In(kst).Format("2006-01-02"), c.reset)
}

func (c *chat) ask(ctx context.Context, text string) string {
	msg := &genai.Content{Role: genai.RoleUser, Parts: []*genai.Part{genai.NewPartFromText(text)}}
	var out []string
	for ev, err := range c.r.Run(ctx, "owner", c.sessionID(), msg, agent.RunConfig{}) {
		if err != nil {
			return "에이전트 오류: " + err.Error()
		}
		if ev == nil || ev.LLMResponse.Content == nil {
			continue
		}
		for _, p := range ev.LLMResponse.Content.Parts {
			if p.FunctionCall != nil {
				log.Printf("도구 호출: %s %v", p.FunctionCall.Name, p.FunctionCall.Args)
			}
			if ev.IsFinalResponse() && p.Text != "" && !p.Thought {
				out = append(out, strings.TrimSpace(p.Text))
			}
		}
	}
	if len(out) == 0 {
		return "(답이 비어 있다. 다시 말해 주세요)"
	}
	return strings.Join(out, "\n")
}

// logFailures는 LLM 서버 요청이 실패하면 실제 주소와 서버의 에러 본문을 찍는다.
type logFailures struct{ base http.RoundTripper }

func (t logFailures) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		log.Printf("LLM 요청 실패 %s %s: %v", req.Method, req.URL, err)
		return resp, err
	}
	if resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2000))
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(body))
		log.Printf("LLM 요청 %s %s → HTTP %d\n%s", req.Method, req.URL, resp.StatusCode, body)
	}
	return resp, nil
}
