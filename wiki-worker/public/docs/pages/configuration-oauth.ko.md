# OAuth 토큰

Copilot, Codex, Grok 토큰이 저장되는 위치, 로그인 방법, 갱신 방식을 설명합니다.

## 키체인 저장소

세 OAuth 공급자의 토큰은 `go-pkg/filesystem/keychain`이 시스템 키체인(macOS Keychain, Linux `secret-tool`)에 저장합니다.

| 공급자 | 키체인 키 | 로그인 |
|---|---|---|
| Copilot | `COPILOT_OAUTH_TOKEN` | Device flow; `LoginWithCallback`이 표시할 `*DeviceCode`를 넘겨줍니다 |
| Codex | `CODEX_OAUTH_TOKEN` | PKCE 브라우저 콜백(`LoginWithCallback`이 인증 URL을 넘겨줌) 또는 device code(`LoginWithDeviceCode`가 `*DeviceCode`를 넘겨줌); `Login`은 두 방식을 함께 실행하고 먼저 끝난 쪽을 사용합니다 |
| Grok | `GROK_OAUTH_TOKEN` | PKCE 브라우저 콜백; 브라우저가 로컬 콜백에 도달할 수 없으면 `Submit`이 붙여 넣은 코드나 콜백 URL을 받습니다 |

세 공급자 모두 읽을 때 기존 키 `agenvoy.copilot.token`, `agenvoy.codex.token`, `agenvoy.grok-oauth.token`으로 폴백하므로, 기존 설치 환경은 다시 로그인할 필요가 없습니다.

## 로컬 브라우저 없이 로그인

원격 또는 헤드리스 머신에서는 `localhost`로의 브라우저 콜백이 도착하지 않습니다. 이 경우를 두 가지 경로가 처리합니다.

| 공급자 | 경로 | 동작 |
|---|---|---|
| Codex | Device code | `onCode`가 `VerificationURI`(`https://auth.openai.com/codex/device`), `UserCode`, `ExpiresAt`을 받고, 사용자는 아무 기기에서나 코드를 입력합니다. device code 로그인이 없는 계정은 `device code login is not enabled for this account; use the browser login`을 받습니다 |
| Grok | 붙여 넣기 | 승인 후 사용자가 코드나 리디렉션된 URL 전체를 복사합니다. `Submit`은 그 `state`를 대기 중인 로그인과 대조한 뒤 로그인을 완료합니다. `error`를 담은 URL은 그 오류를 반환하며, 같은 로그인에 대한 두 번째 제출이나 대기 중인 로그인이 없을 때의 제출은 거부됩니다 |

Codex와 Copilot의 device code 폴링은 같은 타이밍을 공유합니다. 서버의 `interval`(없으면 `llmrouter.IntervalBackoff`, 5초)마다 폴링하고, `llmrouter.TimeoutWait`(10분)와 서버의 만료 시각 중 이른 쪽에서 멈춥니다. Copilot의 `slow_down` 응답은 간격에 5초를 더하고 폴링을 계속합니다.

## 저장된 토큰 사용

```go
token, err := oauthlogincodex.Load()
if err != nil {
	return err
}
agent, err := router.New(router.Config{Name: "codex@gpt-5.1-codex", Token: token})
```

`core/oauth/login/copilot`, `core/oauth/login/codex`, `core/oauth/login/grok` 아래의 로그인 패키지 이름은 공급자 패키지와 같은 `copilot`, `codex`, `grok`이므로, `oauthlogincopilot`, `oauthlogincodex`, `oauthlogingrok`으로 import하십시오(`oauthlogincodex "github.com/pardnchiu/go-llm-router/core/oauth/login/codex"`). Grok 토큰은 `Name: "grok@<model>"`으로 `router.New`에 전달합니다. `xai@`는 대신 API 키를 받습니다. 저장된 것이 없으면 `Load`는 `nil, nil`을 반환하고, 이때 `router.New`는 `Token is required`로 실패합니다(Grok: `[Invalid] grok: New: APIKey or Token is required`).

## 갱신

`EnsureFresh`(Codex, Grok)는 만료까지 `llmrouter.ExpirySafety`(60초) 이내가 되면 OAuth 토큰을 갱신하고 새 토큰을 키체인에 다시 기록합니다. `EnsureFreshSession`(Copilot)은 세션 만료 60초 이내가 되면 저장된 GitHub 토큰을 새로운 단기 세션 토큰으로 교환하며, 이 토큰은 메모리에만 보관합니다. `expires_in`이 없는 Codex 또는 Grok 토큰 응답은 `llmrouter.ExpiryToken`(1시간) 동안 유효한 것으로 간주합니다. 두 함수 모두 agent가 인증 헤더를 만들 때마다 실행되므로, 장기 실행 프로세스에 별도의 갱신 스케줄러가 필요하지 않습니다.

## 관련 문서

- [OAuth 함수](/ko/api-reference-oauth): `Load`, `Login`, `LoginWithCallback`, `LoginWithDeviceCode`, `Submit`, `EnsureFresh`의 시그니처
