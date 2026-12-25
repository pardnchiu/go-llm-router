# go-llm-router - 문서

최종 업데이트: 2026-12-25

> [README](./README.ko.md)로 돌아가기

## 목차

- [사전 요구 사항](#사전-요구-사항)
- [설치](#설치)
- [설정](#설정)
- [사용법](#사용법)
- [API 레퍼런스](#api-레퍼런스)

## 사전 요구 사항

- Go 1.25 이상
- `github.com/pardnchiu/go-pkg` v0.13.14(유일한 직접 의존성이며 `go get`으로 함께 받아집니다)
- 최소 하나의 공급자 자격 증명:
  - API 키 기반: Anthropic, OpenAI, Gemini, xAI, DeepSeek, Mistral, NVIDIA, Ollama Cloud, OpenRouter, Cloudflare Workers AI
  - OAuth 기반: GitHub Copilot 구독, ChatGPT(Codex) 계정, Grok 계정
  - 자체 호스팅 또는 서드파티의 모든 OpenAI 호환 엔드포인트(`compat`)
  - `claude` CLI를 설치하고 로그인한 Claude Code 구독(`claude-code`)
  - `agy` CLI를 설치하고 로그인한 Antigravity 구독(`agy`)
- macOS Keychain 또는 Linux `secret-tool`(OAuth 공급자 전용, 토큰은 `go-pkg/filesystem/keychain`을 통해 저장됩니다)

## 설치

### 모듈 의존성으로

```bash
go get github.com/pardnchiu/go-llm-router
```

### 소스에서

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

### v0.10.x에서 업그레이드

v1.0.0은 패키지를 인증 방식별로 옮기고 몇몇 식별자의 이름을 바꿨습니다. import와 저장된 공급자 이름을 갱신하세요:

- API 키 공급자: `core/<name>` → `core/api_key/<name>`(`ollamaCloud` / `openRouter` 디렉터리는 이제 `ollamacloud` / `openrouter`)
- `core/claudeCode` → `core/oauth/binary/claudecode`, `core/copilot` → `core/oauth/copilot`(`copilot/response`는 이제 package `response`), `core/openaiCodex` → `core/oauth/codex`(package `codex`)
- OAuth 로그인 흐름: `core/oauth/{codex,copilot,grok}` → `core/oauth/login/{codex,copilot,grok}`, 패키지 이름은 `codex` / `copilot` / `grok`으로 변경
- `core/grokOauth`와 `core/xai`는 `core/grok`으로 통합. 공급자 이름 `grok`(API 키) → `xai`, `grok-oauth` → `grok`으로 바뀌었고 `PROVIDER_GROK_OAUTH`는 제거되었습니다. 예전 `grok-oauth@` 이름은 이제 `compat`으로 넘어갑니다
- `Config.EnableClaude` → `Config.EnableBinary`

## 설정

### 라이브러리 자체

라이브러리는 환경 변수를 전혀 읽지 않으며, 호출자가 모든 자격 증명을 `router.Config`로 전달합니다. OAuth 공급자 토큰은 시스템 keychain에 저장됩니다:

| 공급자 | Keychain 키 | 얻는 방법 |
|---|---|---|
| Copilot | `COPILOT_OAUTH_TOKEN` | `core/oauth/login/copilot.LoginWithCallback`(device flow) |
| Codex | `CODEX_OAUTH_TOKEN` | `core/oauth/login/codex.LoginWithCallback`(PKCE 브라우저 인가) |
| Grok | `GROK_OAUTH_TOKEN` | `core/oauth/login/grok.LoginWithCallback`(PKCE 브라우저 인가) |

세 가지 모두 읽을 때 레거시 키 `agenvoy.<provider>.token`으로 폴백합니다.

`claude-code`와 `agy`는 자체 자격 증명을 저장하지 않습니다. 로컬에 로그인된 `claude` / `agy` CLI를 구동하며, `router.Config.EnableBinary`가 `true`가 아니면 생성을 거부합니다(`New`는 `[Denied] claudecode: New: EnableBinary is required` / `[Denied] agy: New: EnableBinary is required`를 반환합니다).

`agy`는 ACP(`agy acp`) 대신 CLI의 헤드리스 stream-json 모드로 CLI를 구동하며, `claude-code`와 같은 구성을 유지해 두 CLI 공급자가 하나의 구현 패턴을 공유합니다. 이 공급자들은 `Send`만 구현하므로 ACP가 스트리밍하는 사고 텍스트를 받을 곳이 없습니다.

### 애플리케이션 식별자와 User-Agent

시작 시 `llmrouter.SetApp(name, url)`을 한 번 호출하면 아웃바운드 HTTP 요청에 애플리케이션 정보를 표시할 수 있습니다:

```go
llmrouter.SetApp("my-app", "https://example.com")
```

API 키 공급자(`core/api_key/*`)와 Grok API 키 클라이언트는 `llmrouter.WithUserAgent`로 HTTP 클라이언트를 감싸 `User-Agent`가 비어 있을 때 `CurrentApp().Name`(기본값 `pardnchiu/go-llm-router`)을 설정합니다. OpenRouter도 `Send`, `Models`, `Usage` 전반에서 `HTTP-Referer`와 `X-Title`에 `CurrentApp().URL`과 `CurrentApp().Name`을 사용합니다. 빈 이름은 무시됩니다.

## 사용법

### 기본: Agent를 생성하고 요청 보내기

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/router"
)

func main() {
	agent, err := router.New(router.Config{
		Name:   "claude@claude-opus-5",
		APIKey: os.Getenv("ANTHROPIC_API_KEY"),
	})
	if err != nil {
		log.Fatalf("router.New: %v", err)
	}

	out, code, err := agent.Send(context.Background(),
		[]llmrouter.Message{{Role: "user", Content: "Summarize Go generics in one sentence."}},
		nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
	if err != nil {
		log.Fatalf("Send: http %d: %v", code, err)
	}
	if len(out.Choices) == 0 {
		log.Fatal("no choices returned")
	}

	fmt.Println(out.Choices[0].Message.Content)
	fmt.Printf("input=%d output=%d cache_read=%d\n",
		out.Usage.Input, out.Usage.Output, out.Usage.CacheRead)
}
```

### 스트리밍

`SendStream`은 타입 단언으로 얻는 선택적 인터페이스입니다. 스트리밍을 지원하지 않는 에이전트는 단언에 실패합니다.

```go
streamAgent, ok := agent.(llmrouter.StreamAgent)
if !ok {
	return fmt.Errorf("%s does not support streaming", agent.Name())
}

events, err := streamAgent.SendStream(ctx, messages, nil, llmrouter.ReasoningHigh, llmrouter.ModeDefault)
if err != nil {
	var streamErr *llmrouter.StreamError
	if errors.As(err, &streamErr) {
		return fmt.Errorf("%s: http %d: %s", streamErr.Provider, streamErr.Code, streamErr.Body)
	}
	if errors.Is(err, llmrouter.ErrStreamUnsupported) {
		return fmt.Errorf("upstream returned a non-SSE response")
	}
	return err
}

for evt := range events {
	switch evt.Type {
	case llmrouter.StreamEventText:
		fmt.Print(evt.TextDelta)
	case llmrouter.StreamEventReasoning:
		fmt.Print(evt.ReasoningDelta)
	case llmrouter.StreamEventToolCall:
		fmt.Printf("\n[tool] %s %s\n", evt.ToolCall.Name, evt.ToolCall.Arguments)
	case llmrouter.StreamEventUsage:
		fmt.Printf("\n[usage] in=%d out=%d\n", evt.Usage.Input, evt.Usage.Output)
	case llmrouter.StreamEventError:
		return evt.Err
	case llmrouter.StreamEventDone:
		fmt.Printf("\n[done] %s\n", evt.FinishReason)
	}
}
```

모든 SSE 응답은 스트리밍 중에 감시됩니다. 3회 연속 프로브(첫 번째는 30초 후, 이후 10초마다)에서 데이터가 없거나, 텍스트·추론·도구 호출 콘텐츠가 전혀 없는 데이터만 있거나, 최근 16 KiB의 출력이 퇴화된 반복으로 무너지면, 스트림은 `context.DeadlineExceeded`를 감싼 `[Timeout]` 오류로 종료됩니다. 느린 소비자를 기다리는 시간은 계산되지 않으며, SSE keep-alive 주석은 스트림을 유지시킵니다. 단발성 디코딩 불가 프레임은 건너뛰고, 3회 연속이면 `[Upstream]` 오류로 스트림을 종료합니다. Gemini는 몇 분 동안 조용히 추론할 수 있으므로, 첫 프로브를 `TimeoutWait`(10분)로 미루고 대신 HTTP/2 ping으로 끊긴 연결을 감지합니다(프레임 없이 30초가 지나면 전송하고, 20초 동안 응답이 없으면 끊음). 단일 프레임이 64 MiB를 넘으면 스트림은 `[Limit]` 오류로 종료됩니다. 스트림 전체 길이에는 제한이 없습니다.

### 추론 수준과 fast 모드

```go
reasoning, ok := llmrouter.ParseReasoning("xhigh") // none / low / medium / high / xhigh / max
if !ok {
	reasoning = llmrouter.ReasoningDefault          // medium
}

// 모델에 지원 범위를 묻고, 범위를 벗어난 요청은 범위 안으로 조정한다
if limited, ok := agent.(llmrouter.ReasoningAgent); ok {
	low, high := limited.ReasoningLimits()
	reasoning = llmrouter.ClampReasoning(reasoning, low, high, "claude", "claude-opus-5")
}

mode := llmrouter.ModeDefault
if llmrouter.SupportFast("claude", "claude-opus-5") {
	mode = llmrouter.ModeFast
}

out, _, err := agent.Send(ctx, messages, nil, reasoning, mode)
```

### temperature 재정의

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh) // None / Low / Medium / High

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

공급자가 `temperature`를 보낼 때 기본값은 `TEMPERATURE_LOW`(0.3)입니다. `claude`는 `-4-5` / `-4-1`에서 `none`일 때만, `gemini`는 thinking budget 또는 추론하지 않는 모델에서만 보냅니다. `WithTemperature`는 이 값을 `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH`(0.3 / 0.7 / 0.9)로 재정의하며, `TemperatureNone`은 필드를 제거합니다. 재정의는 이미 `temperature`가 있는 요청에만 적용되므로, 이를 거부하는 모델(`SupportTemperature`)과 temperature 필드가 없는 공급자(`codex`, `xai` / `grok`, `claude-code`, `agy`)는 영향을 받지 않습니다. `claude`, `compat`, `deepseek`, `gemini`(`generationConfig` 안), `mistral`, `nvidia`, `ollama-cloud`, `openai`, `openrouter`, `copilot`의 `Send`와 `SendStream`에 적용됩니다.

### CLI 공급자용 도구 스키마 미리 불러오기

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})

out, _, err := agent.Send(ctx, messages, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`claude-code`와 `agy`는 도구를 텍스트로 표현합니다: 프롬프트에 모든 도구 이름을 나열하고 `find_tools`의 스키마만 넣으므로, 나머지는 모델이 필요할 때 조회합니다. `WithPreloadTools`는 지정한 도구의 스키마도 함께 넣어, API 및 OAuth 공급자처럼 처음부터 쓸 수 있게 합니다. 요청의 도구에 없는 이름은 무시되며, 빈 목록이면 `ctx`는 바뀌지 않습니다.

### 도구 호출

```go
params := json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)

tools := []llmrouter.Tool{{
	Type: "function",
	Function: llmrouter.ToolFunction{
		Name:        "get_weather",
		Description: "Get the current weather for a city",
		Parameters:  params,
	},
}}

out, _, err := agent.Send(ctx, messages, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
if err != nil {
	return err
}
for _, call := range out.Choices[0].Message.ToolCalls {
	fmt.Println(call.Function.Name, call.Function.Arguments)
}
```

도구 결과는 `Role: "tool"`과 `ToolCallID`를 붙여 돌려보냅니다. Gemini의 `ThoughtSignature`는 그대로 되돌려 보내야 하며, 그렇지 않으면 다음 턴이 거부됩니다. `Arguments` 또는 `Parameters`가 올바르지 않은 JSON이면 Gemini는 전송 전에 `[Invalid] gemini: tool call ... arguments` / `tool ... parameters`를 반환합니다. 빈 값은 그대로 허용됩니다. Claude도 `Arguments`를 똑같이 처리합니다. JSON 객체가 아니면 `Send`와 `SendStream`은 `[Invalid] claude: tool call ... arguments`를 반환하므로, 그런 호출이 담긴 기록은 고칠 때까지 실패합니다.

`xai`와 `grok`은 모두 요청에 이미 함수 도구가 선언되어 있고 모델이 `grok-*` 채팅 모델(`grok.SupportsXSearch`, `imagine` 모델 제외)일 때 xAI 서버 측 `x_search` 도구를 추가합니다. 도구가 없는 요청에는 아무것도 보내지 않습니다. `x_search`는 xAI 측에서 실행됩니다: Grok이 같은 요청 안에서 X 게시물, 사용자, 스레드를 검색하고 그 결과로 답변합니다. 검색 단계는 `Output`에서 빠지며, xAI는 검색마다 별도로 과금합니다(질문 하나가 여러 번의 검색을 일으킬 수 있음). 도구를 보내지 않는 것 외에는 끌 방법이 없습니다.

### 멀티모달 입력

```go
messages := []llmrouter.Message{{
	Role: "user",
	Content: []llmrouter.ContentPart{
		{Type: "text", Text: "Describe this image."},
		{Type: "image_url", ImageURL: &llmrouter.ImageURL{
			URL: llmrouter.DataURI("image/png", base64.StdEncoding.EncodeToString(raw)),
		}},
	},
}}
```

### 모델 목록 조회

```go
ids, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
if err != nil {
	return err
}

// 이미지 모델만. 동영상 모델은 절대 섞여 들어오지 않는다
images, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{ImageOnly: true})

// gemini / mistral / copilot은 thinking, efforts, endpoints를 담은 ModelInfos도 제공한다
infos, err := gemini.ModelInfos(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
```

### 이미지 생성

이미지 모델은 에이전트의 모델 그 자체이며, 채팅 모델이나 TTS 모델과 같은 방식으로 고릅니다. 예외는 `codex`로, 그 백엔드는 채팅 모델 자체로 생성합니다.

```go
agent, err := router.New(router.Config{Name: "openai@gpt-image-2", APIKey: key})
if err != nil {
	return err
}

imageAgent, ok := agent.(llmrouter.ImageAgent)
if !ok {
	return fmt.Errorf("%s cannot generate images", agent.Name())
}

result, err := imageAgent.GenerateImage(ctx, "A lighthouse at dawn, watercolor", llmrouter.ImageOptions{
	AspectRatio: "16:9",
	Size:        "1k",
	Quality:     "high",
})
if err != nil {
	return err
}
os.WriteFile("out.png", mustDecode(result.B64), 0644)
```

### 음성 인식과 음성 합성

```go
sttAgent, ok := agent.(llmrouter.STTAgent)
if !ok {
	return fmt.Errorf("%s cannot transcribe", agent.Name())
}
text, err := sttAgent.Transcribe(ctx, raw, llmrouter.STTOptions{MimeType: "audio/mp3", Language: "zh"})
if err != nil {
	return err
}

ttsAgent, ok := agent.(llmrouter.TTSAgent)
if !ok {
	return fmt.Errorf("%s cannot speak", agent.Name())
}
speech, err := ttsAgent.Speak(ctx, text.Text, llmrouter.TTSOptions{Voice: "alloy", Format: "mp3"})
if err != nil {
	return err
}
os.WriteFile("out."+strings.TrimPrefix(speech.MimeType, "audio/"), speech.Audio, 0644)
```

### 판정

`router.NewDecision`은 `typesafe@` 또는 `openrouter@`용 판정 에이전트를 생성합니다. `openrouter` 채팅 에이전트도 `llmrouter.DecisionAgent`를 만족합니다.

```go
decider, err := router.NewDecision(router.Config{Name: "typesafe@jev-latest", APIKey: key})
if err != nil {
	return err
}
result, err := decider.Decide(ctx, ticket, map[string]llmrouter.DecisionQuestion{
	"team": {
		Type:         llmrouter.DecisionChoice,
		Instructions: "Which team should own this ticket?",
		Criteria:     map[string]string{"payments": "Checkout or billing", "frontend": "Rendering or layout"},
	},
	"urgency": {
		Type:         llmrouter.DecisionScore,
		Instructions: "How urgent is this ticket?",
		Criteria:     []string{"Can wait", "This week", "Blocking revenue"},
	},
	"is_bug": {Type: llmrouter.DecisionNoul, Instructions: "Is the customer reporting a defect?"},
})
if err != nil {
	return err
}
fmt.Println(result.Answers["team"].Choice, result.Answers["urgency"].Score, result.Answers["is_bug"].Noul)
```

하나의 `questions` 맵을 두 공급자에서 모두 실행하려면, 모든 질문에 `Instructions`를 주고, noul `Criteria`는 `true`와 `false`를 모두 보내거나 아예 보내지 말고, 점수는 10단계 이내로 유지하세요. 앞의 두 가지는 OpenRouter의 필수 조건이고, 세 번째는 TypeSafe의 상한입니다.

### 잔액과 할당량 조회

```go
remaining, err := openrouter.Usage(ctx, llmrouter.Config{APIKey: key})
if err != nil {
	return err
}
if remaining.Balance != nil {
	fmt.Printf("credits left: %.2f\n", *remaining.Balance)
}
```

각 공급자는 자신이 보고하는 필드만 채웁니다. 설정되지 않은 필드는 `nil`로 남습니다.

### 세션 범위 프롬프트 캐싱

```go
ctx = llmrouter.WithSessionID(ctx, conversationID)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

ID는 `SessionUUID`에 의해 안정적인 UUID로 해시되므로, 원시 대화 ID가 프로세스 밖으로 나가지 않습니다. 빈 ID는 `ctx`를 변경하지 않습니다.

| 공급자 | 세션 UUID가 들어가는 곳 |
|---|---|
| `openai` | `prompt_cache_key`(Chat Completions와 Responses) |
| `codex` | `session_id` 헤더 + `prompt_cache_key` |
| `xai` / `grok` | `prompt_cache_key` |
| `cloudflare` | `x-session-affinity` 헤더 |
| `claude-code` | 세션, 모델, 시스템 프롬프트마다 `claude` CLI 프로세스 하나를 재사용(원시 세션 ID) |
| `agy` | 세션, 모델, 시스템 프롬프트마다 `agy` CLI 프로세스 하나를 재사용(원시 세션 ID). `router.Config.StateDir`를 설정하면 재시작 후 `--conversation`으로 대화를 재개 |

`llmrouter.WithCacheTTL(ctx, "1h")`는 `claude-code`를 1시간 프롬프트 캐시로 전환하고 세션을 `router.Config.StateDir` 아래에 영속화하므로, 재시작 후에도 재개됩니다. 그 밖의 값은 5분 캐시를 유지합니다. 상태 파일은 `<StateDir>/<session ID>/`에 저장됩니다. ID에 `/`나 `\`가 들어 있거나 ID가 `.` 또는 `..`이면 대신 `SessionUUID`를 폴더 이름으로 사용하므로, `StateDir` 밖에서 쓰거나 삭제하는 일이 없습니다.

### 자체 호스팅 및 서드파티 호환 엔드포인트

```go
// 명시적 compat 인스턴스
agent, err := router.New(router.Config{
	Name:    "compat[lmstudio]@qwen3-30b",
	BaseURL: "http://127.0.0.1:1234/v1",
	APIKey:  "not-needed",
})

// 알 수 없는 접두사는 compat으로 넘어가며, Name()은 "groq@llama-3.3-70b"를 반환한다
agent, err = router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

`BaseURL`이 비어 있으면 기본값은 `http://localhost:11434/v1`(Ollama)입니다.

## API 레퍼런스

### 인터페이스

```go
type Agent interface {
	Name() string
	Send(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (*Output, int, error)
}

type StreamAgent interface {
	SendStream(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (<-chan StreamEvent, error)
}

type ReasoningAgent interface {
	ReasoningLimits() (min, max Reasoning)
}

type ImageAgent interface {
	GenerateImage(ctx context.Context, prompt string, opts ImageOptions) (*ImageResult, error)
}

type STTAgent interface {
	Transcribe(ctx context.Context, audio []byte, opts STTOptions) (*STTResult, error)
}

type TTSAgent interface {
	Speak(ctx context.Context, text string, opts TTSOptions) (*TTSResult, error)
}

type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}
```

`Agent`는 필수이며, 나머지 인터페이스는 모두 타입 단언으로 얻습니다.

import 경로는 `github.com/pardnchiu/go-llm-router/core`이고 선언된 패키지 이름은 `llmrouter`이므로, 심볼은 `llmrouter.Agent`처럼 참조합니다.

### router

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name`은 `provider@model`. `Token`은 OAuth 공급자용으로 `*llmrouter.CopilotToken` / `*llmrouter.CodexToken` / `*llmrouter.GrokToken`을 담음. `EnableBinary`와 `StateDir`는 `claude-code`와 `agy`에만 적용 |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | 접두사에 맞는 Agent를 생성. `@`를 포함한 알 수 없는 접두사는 `compat[<prefix>]@<model>`이 됨 |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | `typesafe@` 또는 `openrouter@`용 판정 에이전트를 생성. 그 밖의 접두사는 `[Invalid] router.NewDecision: ...`을 반환 |

### 공급자 접두사

| 접두사 | 패키지 | 자격 증명 | 스트리밍 | 추가 기능 |
|---|---|---|---|---|
| `claude@` | `core/api_key/claude` | `APIKey` | ✓ | — |
| `openai@` | `core/api_key/openai` | `APIKey` | ✓ | 이미지, STT, TTS |
| `gemini@` | `core/api_key/gemini` | `APIKey` | ✓ | 이미지, STT, TTS, `ModelInfos`, `cachedContents` 프리픽스 캐시 |
| `xai@` | `core/grok` | `APIKey` | ✓ | 이미지 |
| `deepseek@` | `core/api_key/deepseek` | `APIKey` | ✓ | `Usage` |
| `mistral@` | `core/api_key/mistral` | `APIKey` | ✓ | `ModelInfos` |
| `nvidia@` | `core/api_key/nvidia` | `APIKey` | ✓ | — |
| `ollama-cloud@` | `core/api_key/ollamacloud` | `APIKey` | ✓ | — |
| `openrouter@` | `core/api_key/openrouter` | `APIKey` | ✓ | 이미지, STT, TTS, 판정, `Usage` |
| `cloudflare@` | `core/api_key/cloudflare` | `APIKey` + `AccountID` + `GatewayID` | ✓ | — |
| `compat@` / `compat[name]@` | `core/api_key/compat` | `APIKey` + `BaseURL` | ✓ | — |
| `copilot@` | `core/oauth/copilot` | `*llmrouter.CopilotToken` | ✓ | `Usage`, `ModelInfos` |
| `codex@` | `core/oauth/codex` | `*llmrouter.CodexToken` | ✓ | 이미지, `Usage` |
| `grok@` | `core/grok` | `*llmrouter.GrokToken` | ✓ | 이미지, `Usage` |
| `claude-code@` | `core/oauth/binary/claudecode` | 로컬 `claude` CLI + `EnableBinary` | — | `Usage` |
| `agy@` | `core/oauth/binary/agy` | 로컬 `agy` CLI + `EnableBinary` | — | `Usage` |
| `typesafe@` | `core/api_key/typesafe` | `APIKey` | — | 판정 전용, `router.NewDecision`으로 생성 |

모든 공급자 패키지는 `New(llmrouter.Config) (*Agent, error)`를 제공합니다. `grok.New`는 `Token`이 `*llmrouter.GrokToken`을 담고 있으면 `grok@<model>`을, 그렇지 않으면 `APIKey`로 `xai@<model>`을 생성하며, 둘 다 없으면 `[Invalid] grok: New: APIKey or Token is required`를 반환합니다. `compat`을 제외한 모두가 `Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)`를 제공합니다. `claude-code`는 필터를 받지 않고(`Models(ctx, llmrouter.Config)`) CLI가 해석하는 모델을 반환합니다. `agy`도 필터를 받지 않으며 `agy models`의 기본 모델 이름을 반환하고, 추론 수준을 해당 모델이 공개한 가장 가까운 effort(`--effort`)에 매핑합니다. `typesafe.Models(ctx, llmrouter.Config)`도 필터를 받지 않습니다.

접두사 문자열은 `llmrouter.PROVIDER_*` 상수로 export되며, `llmrouter.Providers()`는 모든 내장 채팅 접두사를 CLI(`claude-code`, `agy`), OAuth(`codex`, `grok`, `copilot`), API 키(`claude`, `openai`, `gemini`, `xai`, `openrouter`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `cloudflare`) 순으로 묶어 나열합니다. `compat`과 `typesafe`는 제외됩니다.

### 추론 수준

| 상수 | 문자열 | 별칭 |
|---|---|---|
| `ReasoningNone` | `none` | — |
| `ReasoningLow` | `low` | `minimal` |
| `ReasoningMedium` | `medium`(`ReasoningDefault`) | — |
| `ReasoningHigh` | `high` | — |
| `ReasoningXHigh` | `xhigh` | `extra` |
| `ReasoningMax` | `max` | `ultra` |

| 함수 | 시그니처 | 설명 |
|---|---|---|
| `ParseReasoning` | `func(s string) (Reasoning, bool)` | 파싱할 수 없으면 `ReasoningDefault, false`를 반환 |
| `ClampReasoning` | `func(r, lo, hi Reasoning, provider, model string) Reasoning` | 범위로 조정할 때마다 디버그 로그를 남김 |
| `OpenAIEffortRange` | `func(model string) (low, high Reasoning)` | OpenAI 모델 세대별 effort 범위 |

`claude`는 모델 ID에 따라 범위가 정해집니다: `-4-5` / `-4-1`은 `high`까지의 thinking budget을 사용하고 `none`은 thinking 없이 `temperature` 0.3(`TEMPERATURE_LOW`)로 보냅니다. `opus-5`는 `low`부터 시작하므로 `none`은 `low`로 조정됩니다. `sonnet-5`는 `none`을 `thinking: {"type": "between_tools"}`로 보냅니다. `fable` / `mythos`는 `thinking`을 생략합니다. 그 밖의 모든 ID는 `thinking: {"type": "disabled"}`를 보냅니다.

`gemini`는 모델 ID에 따라 범위가 정해집니다: `gemini-3` / `gemini-4` / `-latest`는 `low`부터 `high`까지의 `thinkingLevel`을, `gemini-2.5-*`는 `none`부터 `high`까지의 thinking budget을 사용합니다. `deepseek`는 `none`부터 `max`까지이며 수준을 `reasoning_effort`로 보냅니다.

### 모드

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `ModeDefault` / `ModeFast` | `Mode` | `fast`는 각 벤더의 우선 tier에 매핑 |
| `ParseMode` | `func(s string) (Mode, bool)` | `default` / `fast`를 받음 |
| `SupportFast` | `func(providerName, model string) bool` | 모델 세대가 fast tier를 제공하는지 판단 |
| `WarnFastDowngrade` | `func(providerName, model, tier string)` | 실제 제공된 tier가 `fast`도 `priority`도 아니면 경고 |

### 모델 필터

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `ModelFilter` | `struct{ TextOnly, STTOnly, TTSOnly, ImageOnly, DecisionOnly bool }` | 여러 플래그는 교집합으로 적용. `DecisionOnly`는 `openrouter`만 따름 |
| `IsTextModel` / `IsSTTModel` / `IsTTSModel` / `IsImageModel` | `func(id string) bool` | 마커 기반 분류. `IsImageModel`은 동영상 모델을 제외 |
| `MatchModelFilter` | `func(id string, filter ModelFilter) bool` | `openai`, `gemini`, `xai`, `grok` 목록 조회에서 사용. `DecisionOnly`는 무시 |
| `ModelInfo` | `struct{ ID string; Thinking bool; Efforts, Endpoints []string }` | `ModelInfos`가 반환하는 요소 타입 |

플래그 지원은 공급자마다 다르며, 지원하지 않는 플래그는 거부되지 않고 무시됩니다:

| 공급자 | `TextOnly` | `STTOnly` | `TTSOnly` | `ImageOnly` | 출처 |
|---|---|---|---|---|---|
| `openai`, `gemini`, `xai`, `grok` | ✓ | ✓ | ✓ | ✓ | 모델 ID 마커 |
| `openrouter` | ✓ | ✓ | ✓ | ✓ | `/api/v1/images/models`, `/api/v1/models?output_modalities=speech` / `transcription` / `decisions`(`DecisionOnly`) |
| `cloudflare` | ✓ | ✓ | ✓ | — | Workers AI 작업 이름 |
| `claude`, `copilot`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `codex` | ✓ | — | — | — | 모델 ID 마커 |

### 메시지와 출력

| 타입 | 설명 |
|---|---|
| `Message` | `Role` / `Content`(`string` 또는 `[]ContentPart`) / `ReasoningContent` / `ToolCalls` / `ToolCallID` |
| `ContentPart`, `ImageURL` | `text`와 `image_url` 파트. `image_url`은 data URI를 받음 |
| `Tool`, `ToolFunction` | `Parameters`를 `json.RawMessage`로 받는 OpenAI 형태의 도구 정의 |
| `ToolCall` | Gemini의 `ThoughtSignature`를 담음 |
| `Output`, `OutputChoices` | `Choices` / `Usage` / `ServiceTier` / `Error` |
| `Usage` | `Input` / `Output` / `CacheCreate` / `CacheRead`. 각 벤더의 필드 이름을 흡수하는 커스텀 `UnmarshalJSON` 보유 |

`Usage.UnmarshalJSON`은 `prompt_tokens`를 `input_tokens`에, `completion_tokens`를 `output_tokens`에 더한 뒤, `prompt_tokens_details.cached_tokens`를 `Input`에서 빼서 `CacheRead`로 합치므로 캐시 적중이 이중으로 과금되지 않습니다. Gemini는 `thoughtsTokenCount`를 `Output`에 포함합니다.

### 스트리밍

| 심볼 | 설명 |
|---|---|
| `StreamEvent` | `Type`은 `text` / `reasoning` / `tool_call` / `usage` / `done` / `error` |
| `ToolCallDelta` | `Index`와 `ThoughtSignature`를 가진 스트리밍 도구 호출 증분 |
| `StreamError` | `Provider` / `Code` / `Body`를 담음. `errors.As`로 업스트림 상태를 복원 |
| `ErrStreamUnsupported` | 업스트림이 비 SSE 콘텐츠로 응답하면 `StreamError.Err`에 감싸짐 |
| `OpenStream` | `func(ctx, client, url, headers, body, label) (*http.Response, error)` |
| `StreamChat` / `StreamResponses` | Chat Completions와 Responses API SSE를 파싱해 이벤트 채널로 만듦 |
| `ScanSSE` | `func(reader *bufio.Reader, handle func(event, data string) bool) error`. 단일 프레임이 `StreamBodyLimit`을 넘으면 `[Limit]`을 반환 |
| `WatchIdle` | `func(body io.ReadCloser, label string) io.ReadCloser`. SSE 본문을 유휴 및 반복 감시기로 감쌈(`OpenStream`이 적용) |
| `SetIdleWindow` | `func(body io.Reader, probe time.Duration)`. 감시 대상 본문의 첫 프로브 지연을 교체. Gemini는 `TimeoutWait`를 설정 |
| `TouchIdle` | `func(body io.Reader, deltas ...string)`. 파서가 프레임을 콘텐츠로 표시하고 그 텍스트를 반복 감지에 전달 |
| `DecodeFrame` | `func(body io.Reader, label, data string, v any) (bool, error)`. 디코딩할 수 없는 프레임을 건너뛰고, 3회 연속(감시되지 않는 본문에서는 첫 번째)이면 오류 |
| `StreamProbeInterval` / `StreamRecheckInterval` / `StreamMaxProbeFailures` | 30초 / 10초 / 3 |
| `StreamRepeatWindow` / `StreamRepeatMaxPeriod` / `StreamRepeatMaxBytes` / `StreamRepeatCheckBytes` | 16 KiB 윈도우, 최장 4 KiB 반복 구간, 서로 다른 4바이트, 512바이트마다 검사 |
| `StreamBodyLimit` / `ErrorBodyLimit` / `ErrorFrameLimit` / `JSONBodyLimit` | 읽기 상한 64 MiB / 8 KiB / 512 B / 64 KiB. `StreamBodyLimit`은 단일 SSE 프레임(스트림 전체가 아님)과 OpenAI 음성 다운로드를 제한 |

### 이미지

```go
type ImageOptions struct {
	AspectRatio string // "1:1" "16:9" "4:3"
	Size        string // "1k" "2k" "4k"
	Quality     string // "low" "medium" "high"
	RefImageB64 string
	RefMime     string
}

type ImageResult struct {
	B64      string
	MimeType string
	Revised  string
}
```

| 공급자 | 이미지 모델 | 엔드포인트 | 결과 |
|---|---|---|---|
| `openai` | 에이전트 모델, 예: `openai@gpt-image-2` | `/v1/images/generations`, 참조 이미지가 있으면 `/v1/images/edits` | PNG(`output_format`), `Revised` 설정 |
| `codex` | 백엔드 기본값 | ChatGPT Codex Responses, `image_generation` 도구 | PNG, `Revised` 설정 |
| `gemini` | 에이전트 모델, 예: `gemini@gemini-3.1-flash-image` | `:generateContent` | JPEG |
| `xai` / `grok` | 에이전트 모델, 예: `xai@grok-imagine-image-2.0` | `/v1/images/generations`와 `/v1/images/edits` | JPEG |
| `openrouter` | 에이전트 모델, 예: `openrouter@google/gemini-2.5-flash-image` | `/api/v1/images` | 응답의 `media_type` |

| 옵션 | `openai` | `codex` | `gemini` | `xai` / `grok` | `openrouter` |
|---|---|---|---|---|---|
| `AspectRatio` + `Size` | `WIDTHxHEIGHT` 형식의 `size` | 엔드포인트가 무시 | `imageConfig.aspectRatio` / `.imageSize` | `aspect_ratio` / `resolution`, `4k`는 `2k`로 제한 | `aspect_ratio` / `resolution` |
| `Quality` | `quality` | 엔드포인트가 무시 | 대응 항목 없음 | `quality` | `quality` |
| `RefImageB64` | `/v1/images/edits`의 `image` 파일 필드 | `input_image` 파트 | `inline_data` 파트 | `/v1/images/edits`의 `image.url` | `input_references` data URL |

`ImagePixelSize`는 `Size`를 **짧은** 변에 적용합니다: `16:9` + `1k`는 `1824x1024`가 됩니다. 대신 긴 변을 스케일하면 엔드포인트의 최소 픽셀 수에 못 미쳐 거부됩니다. ChatGPT Codex 백엔드는 항상 `quality: low`의 `1254x1254`로 응답하므로, `codex`는 두 옵션 모두 전달하지 않습니다.

### 오디오

```go
type STTOptions struct{ Prompt, Language, MimeType string }
type TTSOptions struct{ Voice, Format string } // wav(기본값) / mp3 / opus / aac / flac / pcm
```

| 공급자 | STT | TTS | 비고 |
|---|---|---|---|
| `openai` | `/v1/audio/transcriptions` | `/v1/audio/speech` | 모델은 에이전트 모델. 기본 음성 `alloy`. 오디오가 64 MiB를 넘으면 `[Limit]`을 반환 |
| `openrouter` | multipart `/api/v1/audio/transcriptions` | `/api/v1/audio/speech` | `Voice`가 비어 있으면 OpenRouter 카탈로그에서 해당 모델의 `supported_voices` 첫 항목으로 결정. 목록에 없는 음성은 유효한 목록과 함께 로컬에서 실패. `mp3`만 그대로 통과하며, 그 밖의 `Format`은 `pcm`을 요청해 `WrapPCM16`으로 WAV를 반환. 오디오가 256 MiB를 넘으면 `[Limit]`을 반환하므로, 긴 텍스트는 `mp3`를 쓰거나 나눠서 보냄 |
| `gemini` | `:generateContent`를 통한 축어 트랜스크립트 | `:generateContent`의 `AUDIO` 모달리티 | 기본 음성 `Kore`. PCM은 `WrapPCM16`으로 WAV에 감쌈 |

| 함수 | 시그니처 | 설명 |
|---|---|---|
| `PCMRate` | `func(mime string) int` | `audio/L16;rate=24000`에서 레이트를 읽고, 없으면 `24000` |
| `WrapPCM16` | `func(pcm []byte, rate int) ([]byte, error)` | 44바이트 WAV 헤더를 앞에 붙임. 레이트가 0 이하이거나 너무 크면 `[Invalid]`, PCM이 WAV 크기 필드를 넘으면 `[Limit]` 반환 |
| `DataURI` | `func(mime, b64 string) string` | mime이 비어 있으면 `image/png`를 기본값으로 사용 |

### 판정

```go
type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}

type DecisionQuestion struct {
	Type         DecisionType // DecisionNoul / DecisionChoice / DecisionScore
	Instructions any
	Criteria     any
}

type DecisionAnswer struct {
	Type          DecisionType
	Noul          float64
	Choice        string
	Score         float64
	Confidence    *float64
	Probabilities map[string]float64
	Legend        map[string]any
}

type DecisionResult struct {
	Model   string
	Answers map[string]DecisionAnswer
	Usage   Usage
}
```

| `Type` | `Criteria` | 답변 |
|---|---|---|
| `DecisionNoul` | 선택 사항 `{"true": ..., "false": ...}` | 0–1 범위의 `Noul` |
| `DecisionChoice` | 선택지 → 설명의 필수 맵 | `Choice`, `Confidence`, 선택지별 `Probabilities` |
| `DecisionScore` | 단계를 순서대로 나열한 필수 슬라이스 | `Score`(확률 가중 인덱스), `Confidence`, `Legend`, 단계별 `Probabilities` |

| 공급자 | 패키지 | 엔드포인트 | `Models` |
|---|---|---|---|
| `typesafe@` | `core/api_key/typesafe` | `POST https://api.typesafe.ai/v1/systemone` | `typesafe.Models(ctx, llmrouter.Config)`, 필터 없음 |
| `openrouter@` | `core/api_key/openrouter` | `POST https://openrouter.ai/api/alpha/decisions` | `ModelFilter{DecisionOnly: true}`를 지정한 `openrouter.Models` |

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `DecisionBody` | `func(model string, state any, questions map[string]DecisionQuestion) (map[string]any, error)` | 공유 요청 빌더. 모델이 비었거나, `state`가 nil이거나, `questions`가 비었거나, 알 수 없는 `Type`이면 네트워크 호출 전에 `[Invalid] decision...`을 반환 |
| `DecisionResponse` / `(DecisionResponse).Result` | `struct` / `func(label string) (*DecisionResult, error)` | 공유 와이어 디코더. `answers`가 비어 있으면 `[Upstream] <label>: response has no answers`를 반환 |
| `typesafe.New` | `func(config llmrouter.Config) (*Agent, error)` | `Name`과 `Decide`를 가진 판정 전용 에이전트. `APIKey`가 비어 있으면 `[Denied]`를 반환 |

`Usage.CacheRead`는 OpenRouter의 `input_tokens_details.cached_tokens`에서 채워집니다. TypeSafe는 캐시 토큰을 보고하지 않습니다.

### OAuth

`core/oauth/login/copilot`, `core/oauth/login/codex`, `core/oauth/login/grok`(패키지 `copilot` / `codex` / `grok`, 공급자 패키지와의 충돌을 피하기 위해 `oauthlogincopilot` / `oauthlogincodex` / `oauthlogingrok`으로 import)은 같은 형태를 제공합니다:

| 함수 | 시그니처 | 설명 |
|---|---|---|
| `Load` | `func() (*llmrouter.XxxToken, error)` | keychain에서 토큰을 읽고 디코딩 |
| `HasToken` | `func() bool` | 로그인 여부를 반환 |
| `ClearToken` | `func() error` | 레거시 키를 포함해 토큰을 삭제 |
| `LoginWithCallback` | `func(ctx, onCode/onURL) (*llmrouter.XxxToken, error)` | Copilot은 device flow(`*DeviceCode` 전달), Codex와 Grok은 PKCE 인가 URL. Codex와 Grok의 콜백은 `state`가 일치하지 않는 요청을 무시 |
| `Login` | `func(ctx, onURL, onCode) (*llmrouter.CodexToken, error)` | Codex 전용: 브라우저 콜백 로그인과 device code 로그인을 동시에 실행하고 먼저 얻은 토큰을 반환 |
| `LoginWithDeviceCode` | `func(ctx, onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)` | Codex 전용: 로컬 브라우저 없는 device code 로그인, 최대 `TimeoutWait`까지 폴링 |
| `Submit` | `func(input string) error` | Grok 전용: 붙여넣은 인가 코드 또는 전체 콜백 URL로 대기 중인 `LoginWithCallback`을 완료 |
| `EnsureFresh` / `EnsureFreshSession` | `func(ctx, token[, refresh]) (...)` | 만료 `ExpirySafety`(60초) 전에 갱신. Copilot은 추가로 단기 세션 토큰을 교환. Codex와 Grok은 로그인과 갱신 모두에서 HTTP 200이 아니거나 액세스 토큰이 없는 토큰 응답을 거부하고 오류를 반환 |

### 사용량 조회

```go
type UsageRemaining struct {
	FiveHour *float64 // 5시간 윈도우의 남은 비율
	Week     *float64 // 주간 윈도우의 남은 비율
	Balance  *float64 // 계정 잔액 또는 남은 크레딧
	Total    *float64 // 전체 할당량의 남은 비율
}
```

모든 패키지가 `Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error)`를 제공합니다:

| 패키지 | 자격 증명 | 설정되는 필드 |
|---|---|---|
| `core/api_key/openrouter` | `APIKey` | `Balance`(`total_credits - total_usage`) |
| `core/api_key/deepseek` | `APIKey` | `Balance` |
| `core/oauth/copilot` | `Token` | `Total`(chat 또는 premium interactions) |
| `core/oauth/codex` | `APIKey`, 선택적 `AccountID` | `FiveHour`, `Week` |
| `core/grok` | `APIKey`(OAuth 액세스 토큰만) | `Total`(크레딧) |
| `core/oauth/binary/claudecode` | 없음(`claude -p /usage` 실행) | `FiveHour`, `Week` |
| `core/oauth/binary/agy` | `Model`(`agy -p /usage` 실행. `gemini*` 모델은 `Gemini Models` 할당량 그룹을, 그 외는 `Claude and GPT models`를 읽음) | `FiveHour`, `Week` |

### 기타

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong`(15분) 타임아웃 |
| `NewStreamHTTPClient` | `func() *http.Client` | `TimeoutHTTPShort`(15초) 응답 헤더 타임아웃을 추가. `codex`, `xai` / `grok`, Codex / Grok OAuth 요청에서 사용 |
| `App` / `SetApp` / `CurrentApp` | `struct{Name, URL}` / `func(name, url string)` / `func() App` | `User-Agent`와 OpenRouter `HTTP-Referer` / `X-Title` 헤더에 쓰이는 프로세스 전역 원자적 앱 식별자. 기본값은 `DEFAULT_APP_NAME`(`pardnchiu/go-llm-router`)과 `DEFAULT_APP_URL` |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | `User-Agent`가 비어 있을 때 `CurrentApp().Name`을 설정하는 transport로 클라이언트를 복제. API 키 공급자와 Grok API 키 클라이언트에서 사용 |
| `TimeoutHTTPShort` / `TimeoutHTTPLong` / `TimeoutWait` | `time.Duration` | 15초: 목록·사용량·헤더 타임아웃 / 15분: 요청 타임아웃 / 10분: device code 대기와 Gemini 유휴 윈도우 |
| `IntervalBackoff` / `ExpiryToken` / `ExpirySafety` | `time.Duration` | 5초: device code 폴링 간격 / 1시간: 기본 토큰 수명과 Gemini 캐시 TTL / 60초: 갱신 여유 |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude, `gpt-5` 계열, `deepseek-reasoner`, Gemini 프리뷰는 `temperature`를 거부 |
| `ResponsesAPI` | `func(providerName, model string) bool` | OpenAI와 Copilot에서 Chat Completions 대신 Responses를 선택할지 결정 |
| `Temperature` / `WithTemperature` / `ApplyTemperature` | `int` / `func(ctx, t Temperature) context.Context` / `func(ctx, body map[string]any)` | `TemperatureNone` / `Low` / `Medium` / `High`. 공급자는 이미 `temperature`가 있는 요청 본문에 `ApplyTemperature`를 적용 |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3(기본) / 0.7 / 0.9 |
| `WithPreloadTools` / `PreloadTools` | `func(ctx, names []string) context.Context` / `func(ctx) []string` | `claude-code`와 `agy`가 처음부터 스키마를 넣는 도구 이름. 빈 목록이면 `ctx`는 바뀌지 않음 |
| `StripReasoning` | `func(messages []Message) []Message` | `ReasoningContent`를 비운 복사본을 반환. OpenAI 호환 공급자와 `copilot`이 전송 전에 적용 |
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | 프롬프트 캐싱용 세션 ID를 부착. 빈 ID는 무시 |
| `SessionID` / `SessionUUID` | `func(ctx context.Context) string` | 원시 ID 또는 그 SHA-256 기반 UUID. 설정되지 않았으면 빈 값 |
| `WithCacheTTL` / `CacheTTL` | `func(ctx, ttl string) context.Context` / `func(ctx) string` | 프롬프트 캐시 TTL을 요청. `claude-code`만 읽음(`"1h"`, 그 외에는 5분) |
| `PROVIDER_*` / `Providers` | `const string` / `func() []string` | 내장 공급자 접두사 |
| `claudecode.CheckBinary` / `claudecode.Is` | `func() error` / `func(name string) bool` | `claude` CLI가 `PATH`에 있는지 확인. 이름이 `claude-code` 접두사를 쓰는지 반환 |
| `agy.CheckBinary` / `agy.Is` | `func() error` / `func(name string) bool` | `agy` CLI가 `PATH`에 있는지 확인. 이름이 `agy` 접두사를 쓰는지 반환 |
| `texttool.ErrEmptyReply` | `error` | `[Upstream] reply: neither an answer nor tool calls`. CLI 응답에 텍스트도 도구 호출도 없을 때(`claude: ...` / `agy: ...`로 감싸서) 반환 |
| `texttool.SessionDir` | `func(ctx context.Context) string` | CLI 공급자의 세션 상태를 담는 폴더 이름. 원시 세션 ID, 또는 ID가 안전한 단일 경로 요소가 아니면 `SessionUUID` |
| `HTTPErrorLabel` | `func(code int, err error) string` | HTTP 실패의 오류 레이블: context 오류면 `Canceled` / `Timeout`, 응답이 없으면 `Unavailable`, 그다음 상태 코드로 판단(`Invalid`, `Denied`, `Limit`, `Not found`, `Conflict`, `Timeout`, `Unavailable`), 그 외에는 `Upstream` |
| `TruncateFrame` | `func(data string) string` | 오류 메시지 속 SSE 프레임을 512바이트로 제한 |
| `summary.VoiceReply` | `func(ctx, text string) (string, error)` | keychain의 `GEMINI_API_KEY`를 사용해 Gemini로 320자를 넘는 텍스트를 말하기 좋은 응답으로 압축 |

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
