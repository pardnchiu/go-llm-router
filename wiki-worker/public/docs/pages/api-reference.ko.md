# 인터페이스와 라우터

Agent 인터페이스, `router` 팩토리, 그리고 각 공급자 패키지가 내보내는 항목입니다. 타입은 패키지 `llmrouter`를 선언하는 `github.com/pardnchiu/go-llm-router/core`에 있고, 팩토리는 `core/router`에 있습니다.

## 인터페이스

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

## router

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name`은 `provider@model`; `EnableBinary` / `StateDir`는 `claude-code@`와 `agy@`에만 적용 |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | 접두사에 맞는 에이전트를 생성; `@`를 포함한 알 수 없는 접두사는 `compat[<prefix>]@<model>`이 됨 |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | `Name`과 `APIKey`로 `typesafe@` 또는 `openrouter@`용 판정 에이전트를 생성; 그 밖의 접두사는 `[Invalid] router.NewDecision: ...`을 반환 |

## 공급자 이름

`core`는 공급자 접두사마다 끝의 `@`를 뺀 상수를 하나씩 선언합니다. 이름은 `llmrouter.PROVIDER_GEMINI + "@" + model`처럼 조합합니다. `Providers()`는 `compat`을 제외한 모든 채팅 접두사를 CLI(`claude-code`, `agy`) → OAuth(`codex`, `grok`, `copilot`) → API 키(`claude`, `openai`, `gemini`, `xai`, `openrouter`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `cloudflare`) 순으로 묶어 반환하므로, `typesafe`는 포함되지 않습니다.

| 상수 | 값 |
|---|---|
| `PROVIDER_CLAUDE_CODE` | `claude-code` |
| `PROVIDER_AGY` | `agy` |
| `PROVIDER_CODEX` | `codex` |
| `PROVIDER_GROK` | `grok` (xAI OAuth 구독) |
| `PROVIDER_COPILOT` | `copilot` |
| `PROVIDER_CLAUDE` | `claude` |
| `PROVIDER_OPENAI` | `openai` |
| `PROVIDER_GEMINI` | `gemini` |
| `PROVIDER_XAI` | `xai` (xAI API 키) |
| `PROVIDER_OPENROUTER` | `openrouter` |
| `PROVIDER_DEEPSEEK` | `deepseek` |
| `PROVIDER_MISTRAL` | `mistral` |
| `PROVIDER_NVIDIA` | `nvidia` |
| `PROVIDER_OLLAMA_CLOUD` | `ollama-cloud` |
| `PROVIDER_CLOUDFLARE` | `cloudflare` |
| `PROVIDER_COMPAT` | `compat` |
| `PROVIDER_TYPESAFE` | `typesafe` (판정 전용, `router.NewDecision`을 통해 사용) |

## 공급자 패키지

모든 공급자 패키지는 `New(llmrouter.Config) (*Agent, error)`, `(*Agent).Name()`, `Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)`를 노출합니다. `core/api_key/compat`에는 `Models`가 없으며, `claudecode.Models`, `agy.Models`, `typesafe.Models`는 필터 없이 `(ctx, llmrouter.Config)`를 받습니다. `core/api_key/typesafe`는 판정 전용으로, 그 `Agent`에는 `Name`과 `Decide`만 있고 `Send`는 없습니다. `core/grok`은 두 접두사를 담당합니다. `Token`(`*llmrouter.GrokToken`)을 지정한 `grok.New`는 `grok@<model>`을 보고하고, 그렇지 않으면 `APIKey`가 필요하며 `xai@<model>`을 보고합니다. 둘 다 같은 xAI API를 호출하며 `Authorization` 헤더만 다릅니다.

| 패키지 | 접두사 | 추가 내보내기 |
|---|---|---|
| `core/oauth/binary/claudecode` | `claude-code@` | `Usage`, `CheckBinary`, `Is` |
| `core/oauth/binary/agy` | `agy@` | `Usage`, `CheckBinary`, `Is`; `agy -p /usage` 표의 `QUOTA_*` 레이블 |
| `core/oauth/codex` | `codex@` | `Usage` |
| `core/grok` | `grok@` (`Token`) / `xai@` (`APIKey`) | `Usage`, `SupportsXSearch` |
| `core/oauth/copilot` | `copilot@` | `Usage`, `ModelInfos` |
| `core/api_key/claude` | `claude@` | Messages API 와이어 타입 `Output`, `Content` |
| `core/api_key/openai` | `openai@` | `ImageInput`, `ReadImageStream`, `ImageInstructions` |
| `core/api_key/gemini` | `gemini@` | `ModelInfos`; `:generateContent` 와이어 타입 `Content`, `Part`, `InlineData`, `FunctionCall`, `FunctionResponse`, `Output` |
| `core/api_key/openrouter` | `openrouter@` | `Usage`; `(*Agent).Decide` |
| `core/api_key/deepseek` | `deepseek@` | `Usage` |
| `core/api_key/mistral` | `mistral@` | `ModelInfos` |
| `core/api_key/nvidia` | `nvidia@` | — |
| `core/api_key/ollamacloud` | `ollama-cloud@` | — |
| `core/api_key/cloudflare` | `cloudflare@` | — |
| `core/api_key/compat` | `compat@` / `compat[name]@` | — |
| `core/api_key/typesafe` | `typesafe@` (`router.NewDecision` 경유) | `(*Agent).Decide` |

`core/oauth/binary/agy`는 CLI 구동에 쓰는 상수도 내보냅니다.

| 상수 | 값 | 의미 |
|---|---|---|
| `AGENT_PLAIN` / `AGENT_TOOL` | `go-llm-router-plain` / `go-llm-router-tool` | 임시 워크스페이스에 기록되어 `--agent`로 전달되는 사용자 지정 에이전트 이름(도구 정의 없음 / 있음) |
| `IDLE_TIMEOUT` / `REAP_INTERVAL` | `15 * time.Minute` / `time.Minute` | 세션별 유휴 프로세스는 `IDLE_TIMEOUT` 후 정리되며, 정리기는 `REAP_INTERVAL`마다 확인 |
| `STDERR_LIMIT` / `MAX_OUTPUT_LINE` | `8 << 10` / `64 << 20` | 오류 메시지용으로 보관하는 CLI stderr 바이트 수 / 허용되는 가장 긴 stream-json 줄 |
| `STATUS_SUCCESS` | `SUCCESS` | 성공한 턴의 `result.status`; 그 밖의 상태는 `[Upstream]` 오류가 됨 |
| `STEP_STATE_DONE` / `EVENT_STEP_UPDATE` / `EVENT_RESULT` | `DONE` / `step_update` / `result` | stream-json 이벤트 이름; 사용량은 상태가 `DONE`인 `step_update` 이벤트에서 합산되며, `result`가 턴을 종료 |
| `QUOTA_GROUP_GEMINI` / `QUOTA_GROUP_OTHER` | `Gemini Models` / `Claude and GPT models` | `agy -p /usage`의 할당량 그룹; `Usage`는 `gemini*` 모델에 Gemini 그룹을 선택 |
| `QUOTA_FIVE_HOUR` / `QUOTA_WEEK` | `Five Hour Limit Remaining` / `Weekly Limit Remaining` | `UsageRemaining.FiveHour` / `Week`로 읽어 들이는 행 |

각 Go 패키지 이름은 경로의 마지막 요소(`claudecode`, `agy`, `codex`, `grok`, `copilot`, `ollamacloud`, `openrouter`, ...)이므로 import 별칭이 필요하지 않습니다.

## 공유 와이어 헬퍼

여러 어댑터가 import하는, 접두사가 없는 패키지입니다.

| 패키지 | 사용처 | 내보내기 |
|---|---|---|
| `core/oauth/copilot/response` (패키지 `response`; import 별칭 `oauthcopilotresponse`) | `openai`, `codex`, `copilot`, `grok` / `xai` | `ConvertInput`, `ConvertTools`, `ConvertOutput`; Responses API 와이어 타입 `Output`, `ToolCall` |
| `core/oauth/binary/texttool` | `claude-code`, `agy` | CLI를 감싸는 공급자용 텍스트 도구 호출 프로토콜: `ParseReply`, `ErrEmptyReply`, `SplitSystem`, `SpecOf`, `RenderTools`, `Fingerprint`, `Fingerprints`, `ToolNames`, `AnswerIndex`, `AnswerText`, `ContentText`, `Writer`, `WriteInitial`, `WriteMessages`, `BasePrompt`, `ProtocolPrompt`, `DEFAULT_TOOL` |

`core/grok`은 항상 `https://api.x.ai/v1/responses`에 스트림을 요청하므로, 비스트리밍 `Send`는 SSE 본문을 읽어 조립한 `Output` 하나를 반환합니다. 함수 도구가 하나 이상 있고 `grok.SupportsXSearch(model)`이 true인 모델(`imagine`을 제외한 `grok-*` 모델)이면 요청에 `{"type":"x_search"}`가 추가됩니다. 본문 빌더와 SSE 파서는 패키지 내부 구현입니다.

## 관련 문서

- [Agent 계약](/ko/core-concepts): 기능이 별도 인터페이스로 분리된 이유
