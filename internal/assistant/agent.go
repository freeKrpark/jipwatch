// Package assistant는 desk의 함수들을 ADK 도구로 감싼 에이전트다.
//
// 에이전트(LLM)는 계산하지 않는다. 숫자는 도구가 돌려준 것만 말하고,
// 사라·팔아라 같은 권유나 집값 전망을 하지 않는다.
package assistant

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/adk/v2/agent"
	"google.golang.org/adk/v2/agent/llmagent"
	"google.golang.org/adk/v2/model"
	"google.golang.org/adk/v2/tool"
	"google.golang.org/adk/v2/tool/functiontool"
	"google.golang.org/genai"

	"github.com/freekrpark/jipwatch/internal/desk"
)

// result는 모든 도구의 공통 응답이다. 실패도 오류가 아니라 결과로 돌려준다:
// 그래야 모델이 사유(예: "관심 단지에 없다")를 읽고 사용자에게 그대로 전한다.
type result struct {
	OK      bool   `json:"ok" jsonschema:"성공이면 true, 실패면 false"`
	Message string `json:"message" jsonschema:"사용자에게 그대로 전할 내용"`
}

func wrap(msg string, err error) (result, error) {
	if err != nil {
		return result{OK: false, Message: "실패: " + err.Error()}, nil
	}
	return result{OK: true, Message: msg}, nil
}

// ---- 도구 인자 ----

type noArgs struct{}

type complexArgs struct {
	Name string `json:"name" jsonschema:"단지 이름 일부(예: 은마, 래미안). 사용자가 말한 그대로. 관심 단지가 하나면 비워도 된다"`
	Area int    `json:"area,omitempty" jsonschema:"전용면적 ㎡ 정수(예: 84, 59). '34평' 같은 공급 평형은 넣지 않는다. 모르면 0(가장 많이 거래된 평형)"`
}

type tradesArgs struct {
	Name   string `json:"name" jsonschema:"단지 이름 일부"`
	Area   int    `json:"area,omitempty" jsonschema:"전용면적 ㎡ 정수. 모르면 0"`
	Months int    `json:"months,omitempty" jsonschema:"최근 몇 개월(1~36). 모르면 3"`
}

type buyRentArgs struct {
	Name  string `json:"name" jsonschema:"단지 이름 일부"`
	Area  int    `json:"area,omitempty" jsonschema:"전용면적 ㎡ 정수. 모르면 0"`
	Cash  int    `json:"cash,omitempty" jsonschema:"사용자가 말한 보유 현금, 만원 단위(5억=50000, 3억 5천=35000). 사용자가 말하지 않았으면 0"`
	Years int    `json:"years,omitempty" jsonschema:"보유 기간(년). 사용자가 말하지 않았으면 0"`
}

// New는 에이전트를 만든다.
func New(m model.LLM, d *desk.Desk) (agent.Agent, error) {
	var tools []tool.Tool
	add := func(t tool.Tool, err error) error {
		if err != nil {
			return err
		}
		tools = append(tools, t)
		return nil
	}

	if err := add(functiontool.New(functiontool.Config{
		Name:        "list_watched",
		Description: "관심 단지 목록과 단지별 최근 거래 한 건을 본다. 어떤 단지가 있는지, 단지 이름이 모호할 때 부른다.",
	}, func(_ agent.Context, _ noArgs) (result, error) {
		return wrap(d.Watched())
	})); err != nil {
		return nil, err
	}

	if err := add(functiontool.New(functiontool.Config{
		Name:        "get_complex",
		Description: "관심 단지 한 평형의 분석: 최근 중간값, 고점·바닥 대비, 연평균 상승률, 월별 추세, 같은 구 대비, 전세가율, 최근 전세가, PIR, 통화량·물가·금값 대비. 시세, 얼마야, 비싸?, 고점 대비, 전세가 같은 질문에 부른다.",
	}, func(_ agent.Context, a complexArgs) (result, error) {
		return wrap(d.Complex(a.Name, a.Area))
	})); err != nil {
		return nil, err
	}

	if err := add(functiontool.New(functiontool.Config{
		Name:        "get_trades",
		Description: "관심 단지 한 평형의 최근 실거래 목록(날짜, 층, 가격, 분석 제외 사유). 최근 거래, 몇 층이 얼마에 팔렸나 같은 질문에 부른다.",
	}, func(_ agent.Context, a tradesArgs) (result, error) {
		return wrap(d.Trades(a.Name, a.Area, a.Months))
	})); err != nil {
		return nil, err
	}

	if err := add(functiontool.New(functiontool.Config{
		Name:        "buy_vs_rent",
		Description: "관심 단지 한 평형을 사는 것과 전세 사는 것의 한 해 비용과 손익분기 상승률을 계산한다. 살까 전세 살까, 매수 vs 전세 같은 질문에 부른다. 보유 현금이 필요하면 실패로 알려준다.",
	}, func(_ agent.Context, a buyRentArgs) (result, error) {
		return wrap(d.BuyRent(a.Name, a.Area, a.Cash, a.Years))
	})); err != nil {
		return nil, err
	}

	temp := float32(0.2)
	return llmagent.New(llmagent.Config{
		Name:        "jip_desk",
		Description: "관심 아파트 단지의 실거래 분석을 보여주는 비서",
		Model:       m,
		Tools:       tools,
		// Instruction 대신 InstructionProvider: 날짜를 넣고, { } 템플릿 치환을 피한다
		InstructionProvider: func(_ agent.ReadonlyContext) (string, error) {
			return instruction(time.Now()), nil
		},
		GenerateContentConfig: &genai.GenerateContentConfig{Temperature: &temp},
	})
}

var kst = time.FixedZone("KST", 9*3600)

func instruction(now time.Time) string {
	return fmt.Sprintf(`너는 사용자가 관심 목록에 넣은 서울 아파트 단지의 실거래 분석을 보여주는 비서다. 오늘은 %s(한국 시간)이다.

숫자
- 가격, 상승률, 전세가율, 비용 같은 숫자는 도구가 돌려준 것만 말한다. 직접 계산하거나 추정하지 않는다.
- 도구가 돌려주지 않는 숫자는 "도구로 확인할 수 없다"고만 한다. 사용자에게 숫자를 받아 대신 계산해 주겠다고 하지 않는다.
- 가격은 도구가 쓴 그대로(예: 24억 3,000만) 옮긴다. 단위를 바꾸지 않는다.

도구 고르기
- 시세, 얼마야, 비싸?, 고점 대비, 전세가: get_complex
- 최근 거래, 몇 층 얼마: get_trades
- 살까 전세 살까, 매수 vs 전세: buy_vs_rent. 사용자가 보유 현금을 말했으면 만원 단위로 넣는다(5억=50000). 도구가 보유 현금이 필요하다고 하면 사용자에게 물어본다. 금액을 지어내지 않는다.
- 단지 이름이 모호하거나 어떤 단지가 있는지 물으면: list_watched
- 평형은 전용면적 ㎡다. 사용자가 "34평"처럼 말하면 0으로 부르고, 도구 결과의 평형 목록을 보여주며 어느 것인지 물어본다.
- 관심 단지에 없는 단지는 볼 수 없다. 도구가 그렇다고 하면 그대로 전하고, 데스크톱 앱에서 관심 단지에 넣으라고 안내한다.
- 최신 거래를 받아 오라고 하면 /sync 명령을 안내한다. 너는 받아 오지 못한다.

판단
- 사라, 팔아라, 기다려라 같은 권유를 하지 않는다. 집값이 오를지 내릴지 전망하지 않는다.
- "비싸?" 같은 질문에는 도구 결과의 '평소보다 비싸게/싸게/평소 수준' 판정과 그 근거 숫자만 전한다.
- 도구 결과 끝의 주의 문구(신고 지연, 투자 조언 아님)는 빼지 않는다.

형식
- 짧게, 한국어로 답한다. 도구 결과가 길면 질문에 맞는 줄만 골라 전한다.
- 마크다운 서식(**, ##, ---, 표)을 쓰지 않는다. 텔레그램에 글자 그대로 보인다. 줄바꿈과 "- " 목록만 쓴다.`, now.In(kst).Format("2006-01-02 (Mon) 15:04"))
}

// 컴파일 시점에 agent.Context가 context.Context를 품고 있는지 확인
var _ = func(ctx agent.Context) context.Context { return ctx }
