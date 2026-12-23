# 헬퍼 함수

Agent 인터페이스 밖에 있는 독립 헬퍼 함수를 정리합니다.

## HTTP와 모델 검사

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong`(15분) 전체 타임아웃 |
| `NewStreamHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong` 전체 타임아웃에 더해, `http.DefaultTransport` 복제본에 `TimeoutHTTPShort`(15초) 응답 헤더 타임아웃을 적용. `codex`, `grok` / `xai`, Codex / Grok OAuth 요청에서 사용 |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude, `gpt-5` 계열, `deepseek-reasoner`, Gemini preview는 이를 거부 |
| `ResponsesAPI` | `func(providerName, model string) bool` | Chat Completions 대신 Responses를 선택. `openai`의 Responses 경로에서는 system 메시지를 맨 앞의 `developer` input 항목으로 전송. `copilot`에서는 모델의 `supported_endpoints`에 `/responses`와 `/chat/completions`가 모두 없을 때만 적용 |
| `summary.VoiceReply`(`core/api_key/gemini/summary`) | `func(ctx context.Context, text string) (string, error)` | 320자를 넘는 텍스트를 Gemini로 소리 내어 읽기 좋은 답변으로 압축 |

## 시간 상수

| 심볼 | 값 | 용도 |
|---|---|---|
| `TimeoutHTTPShort` | 15 s | 응답 헤더 타임아웃, 모델 목록 / 사용량 조회, OAuth 콜백 서버 read / write, Copilot 모델 조회와 device-flow 폴링 클라이언트 |
| `TimeoutHTTPLong` | 15 min | 요청 클라이언트의 전체 타임아웃 |
| `TimeoutWait` | 10 min | device code 폴링(Codex, Copilot)의 상한과 Gemini 스트림 idle 윈도 |
| `IntervalBackoff` | 5 s | 서버가 간격을 보내지 않을 때의 device code 폴링 간격, Copilot `slow_down` 시 더해지는 증분 |
| `ExpiryToken` | 1 h | 토큰 응답에 `expires_in`이 없을 때의 Codex / Grok 토큰 수명, Gemini 컨텍스트 캐시 TTL |
| `ExpirySafety` | 60 s | 만료 전 토큰을 갱신하고 Gemini 캐시를 만료로 간주하는 여유 시간 |

## 세션

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | 공백을 제거한 세션 ID를 첨부. 빈 ID면 `ctx`를 그대로 반환 |
| `SessionID` | `func(ctx context.Context) string` | 첨부된 ID, 또는 `""` |
| `SessionUUID` | `func(ctx context.Context) string` | ID의 SHA-256을 UUID 형식으로 만든 값. ID가 첨부되지 않았으면 `""` |
| `WithCacheTTL` | `func(ctx context.Context, ttl string) context.Context` | 공백을 제거한 `"1h"` 같은 프롬프트 캐시 TTL을 첨부. 빈 값이면 `ctx`를 그대로 반환 |
| `CacheTTL` | `func(ctx context.Context) string` | 첨부된 TTL, 또는 `""` |

## Temperature

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `Temperature` | `int` | `TemperatureNone`, `TemperatureLow`, `TemperatureMedium`, `TemperatureHigh` |
| `WithTemperature` | `func(ctx context.Context, t Temperature) context.Context` | 요청에 temperature 재정의를 부착 |
| `ApplyTemperature` | `func(ctx context.Context, body map[string]any)` | context에 따라 `body["temperature"]`를 바꾸거나 제거. 본문에 `temperature`가 없으면 아무것도 하지 않음 |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3(공급자 기본값) / 0.7 / 0.9 |

## 앱 식별 및 User-Agent

API 키 기반 공급자 요청에 적용되는 프로세스 전역 앱 식별 설정입니다.

| 심볼 | 시그니처 / 값 | 설명 |
|---|---|---|
| `DEFAULT_APP_NAME` | `"pardnchiu/go-llm-router"` | `SetApp`을 호출하지 않았을 때의 기본 `App.Name` |
| `DEFAULT_APP_URL` | `"https://github.com/pardnchiu/go-llm-router"` | `SetApp`을 호출하지 않았을 때의 기본 `App.URL` |
| `App` | `struct { Name, URL string }` | `CurrentApp`이 반환하는 앱 식별 정보 |
| `SetApp` | `func(name, url string)` | 프로세스 전역 `App`을 원자적으로 설정(앞뒤 공백 제거). `name`이 비어 있으면 무시 |
| `CurrentApp` | `func() App` | 설정된 `App`을 반환하며, 미설정 시 `{DEFAULT_APP_NAME, DEFAULT_APP_URL}` 반환 |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | `client`의 얕은 복사본을 반환하고, 요청에 `User-Agent` 헤더가 없으면 `CurrentApp().Name`을 자동 설정하는 `Transport`로 감쌈 |

- API 키 공급자(`claude`, `openai`, `gemini`, `deepseek`, `mistral`, `nvidia`, `ollamacloud`, `cloudflare`, `compat`, `typesafe`, 그리고 `core/grok`의 `xai` API 키 모드)는 HTTP 클라이언트를 `WithUserAgent`로 감쌉니다.
- `openrouter`는 채팅, 모델 목록, 사용량 조회 요청에 `User-Agent`, `X-OpenRouter-Title`, `HTTP-Referer`(`App.URL`이 비어 있지 않을 때)를 함께 전송합니다.
- OAuth 토큰 공급자(`codex`, `copilot`, `grok` OAuth 모드)에는 `WithUserAgent`가 적용되지 않습니다.

## 요청 헬퍼

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `WithPreloadTools` | `func(ctx context.Context, names []string) context.Context` | `claude-code`와 `agy`가 처음부터 스키마를 넣는 도구 이름. 빈 목록이면 `ctx`를 그대로 반환 |
| `PreloadTools` | `func(ctx context.Context) []string` | 부착된 이름, 없으면 `nil` |
| `StripReasoning` | `func(messages []Message) []Message` | `ReasoningContent`를 비운 `messages` 복사본. OpenAI 호환 공급자와 `copilot`이 전송 전에 적용 |

## 관련 문서

- [세션 캐시 키](/ko/core-concepts-sessions): 키와 TTL을 사용하는 공급자
- [temperature 재정의](/ko/core-concepts-temperature): `temperature`를 보내는 공급자
