# 공급자 자격 증명

각 공급자 접두사에 필요한 `router.Config` 필드를 설명합니다.

## router.Config

라이브러리는 환경 변수를 읽지 않으며, 호출자가 모든 자격 증명(credentials)을 전달합니다.

```go
type Config struct {
	Name    string // provider@model
	APIKey  string
	Token   any    // *llmrouter.CopilotToken / *llmrouter.CodexToken / *llmrouter.GrokToken
	BaseURL string // compat endpoint
	AccountID string // cloudflare
	GatewayID string // cloudflare
	EnableBinary bool   // claude-code, agy
	StateDir     string // claude-code, agy
}
```

## 공급자별 필수 필드

| 접두사 | 필수 | 비고 |
|---|---|---|
| `claude-code@` | `EnableBinary: true` | 로그인된 `claude` CLI가 `PATH`에 있어야 함. 선택적 `StateDir`로 세션을 영속화. `EnableBinary`가 없으면 `New`는 `[Denied] claudecode: New: EnableBinary is required`를 반환 |
| `agy@` | `EnableBinary: true` | 로그인된 Antigravity CLI `agy`가 `PATH`에 있어야 함. 선택적 `StateDir`로 세션을 영속화. 텍스트 전용이며 이미지는 버려짐. `EnableBinary`가 없으면 `New`는 `[Denied] agy: New: EnableBinary is required`를 반환 |
| `codex@` | `Token`(`*llmrouter.CodexToken`) | `ChatGPT-Account-Id` 헤더를 전송. 토큰이 없으면 `[Invalid] codex: New: Token is required`를 반환 |
| `grok@` | `Token`(`*llmrouter.GrokToken`) | xAI OAuth 구독 |
| `copilot@` | `Token`(`*llmrouter.CopilotToken`) | 추가로 수명이 짧은 세션 토큰으로 교환 |
| `claude@` | `APIKey` | — |
| `openai@` | `APIKey` | 최신 세대는 자동으로 Responses API로 전환 |
| `gemini@` | `APIKey` | 프리픽스가 4096 토큰에 도달하면 `cachedContents`를 생성 |
| `xai@` | `APIKey` | console.x.ai API 키. `grok@`과 같은 패키지. `APIKey`와 `Token`이 모두 없으면 `New`는 `[Invalid] grok: New: APIKey or Token is required`를 반환 |
| `deepseek@` | `APIKey` | — |
| `mistral@` | `APIKey` | — |
| `nvidia@` | `APIKey` | — |
| `ollama-cloud@` | `APIKey` | — |
| `openrouter@` | `APIKey` | — |
| `cloudflare@` | `APIKey` + `AccountID` | AI Gateway를 경유. 선택적 `GatewayID`의 기본값은 `default` |
| `compat@` / `compat[name]@` | `BaseURL` | `BaseURL`이 비어 있으면 `http://localhost:11434/v1`이 기본값. `APIKey`는 선택이며, 비어 있으면 `Authorization` 헤더를 보내지 않음 |
| `typesafe@` | `APIKey` | `router.New`가 아닌 `router.NewDecision`으로 생성. 키는 `console.typesafe.ai/keys`에서 발급 |

## 관련 문서

- [Claude Code CLI](/ko/core-concepts-claude-code): `EnableBinary`와 `StateDir`
- [OAuth 토큰](/ko/configuration-oauth): Copilot, Codex, Grok용 `Token` 발급
- [사용자 지정 엔드포인트](/ko/configuration-endpoints): `BaseURL`, `AccountID`, `GatewayID` 예제
