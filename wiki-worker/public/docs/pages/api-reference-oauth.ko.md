# OAuth 함수

`core/oauth/login/copilot`, `core/oauth/login/codex`, `core/oauth/login/grok`의 함수 목록입니다. 패키지 이름이 공급자 패키지와 같은 `copilot`, `codex`, `grok`이므로 `oauthlogincopilot`, `oauthlogincodex`, `oauthlogingrok` alias로 import합니다.

## 함수

| 함수 | Copilot(`oauthlogincopilot`) | Codex(`oauthlogincodex`) / Grok(`oauthlogingrok`) |
|---|---|---|
| `Load` | `func() (*llmrouter.CopilotToken, error)` | `func() (*llmrouter.CodexToken, error)` / `func() (*llmrouter.GrokToken, error)` |
| `HasToken` | `func() bool` | `func() bool` |
| `ClearToken` | `func() error` | `func() error` |
| `LoginWithCallback` | `func(ctx context.Context, onCode func(*DeviceCode)) (*llmrouter.CopilotToken, error)` | `func(ctx context.Context, onURL func(string)) (*llmrouter.CodexToken, error)` / `(*llmrouter.GrokToken, error)` |
| `Login` | — | Codex 전용: `func(ctx context.Context, onURL func(string), onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)`. 브라우저 콜백 로그인과 device code 로그인을 동시에 실행해 먼저 얻은 토큰을 반환하며, 둘 다 실패하면 두 오류를 합쳐 반환 |
| `LoginWithDeviceCode` | — | Codex 전용: `func(ctx context.Context, onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)` |
| `Submit` | — | Grok 전용: `func(input string) error`. 붙여 넣은 인증 코드 또는 전체 콜백 URL로 대기 중인 `LoginWithCallback`을 완료 |
| `EnsureFresh` | — | `func(ctx context.Context, token *llmrouter.CodexToken) (*llmrouter.CodexToken, error)` / `GrokToken` 버전 |
| `EnsureFreshSession` | `func(ctx context.Context, token *llmrouter.CopilotToken, refresh *llmrouter.CopilotRefreshToken) (*llmrouter.CopilotRefreshToken, error)` | — |

## Copilot device-flow 타입

| 타입 | 필드 |
|---|---|
| `DeviceCode` | `DeviceCode`, `UserCode`, `VerificationURI`, `ExpiresIn`, `Interval`. 호출자가 `UserCode`와 `VerificationURI`를 표시할 수 있도록 `onCode`에 전달 |
| `GopilotAccessToken` | `AccessToken`, `TokenType`, `Scope`, `Error`. device flow의 액세스 토큰 폴링 응답 |

## Codex device-code 타입

| 타입 | 필드 |
|---|---|
| `DeviceCode`(`oauthlogincodex`) | `VerificationURI`, `UserCode`, `ExpiresAt`. 호출자가 `UserCode`를 어디에 언제까지 입력해야 하는지 표시할 수 있도록 `onCode`에 전달 |

## 토큰 타입

토큰 타입 `CopilotToken`, `CopilotRefreshToken`, `CodexToken`, `GrokToken`은 `core`에 있으며, `CodexToken`과 `GrokToken`은 `Expired() bool`을 제공합니다.

## 관련 문서

- [OAuth 토큰](/ko/configuration-oauth): keychain 키와 로그인 흐름
