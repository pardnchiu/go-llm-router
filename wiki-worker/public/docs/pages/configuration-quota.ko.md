# 잔액과 할당량

어떤 공급자 패키지가 `Usage` 함수를 제공하며, 각 패키지가 `UsageRemaining`의 어떤 필드를 채우는지 설명합니다.

## 시그니처

아래의 모든 패키지는 동일한 함수를 export합니다.

```go
func Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error)
```

```go
type UsageRemaining struct {
	FiveHour *float64 `json:"five_hour,omitempty"` // percentage left in the 5-hour window
	Week     *float64 `json:"week,omitempty"`      // percentage left in the weekly window
	Balance  *float64 `json:"balance,omitempty"`   // account balance or credits left
	Total    *float64 `json:"total,omitempty"`     // percentage left of the overall quota
}
```

각 공급자는 자신이 보고하는 필드만 설정하고 나머지는 `nil`로 남기므로, 역참조하기 전에 필드를 확인해야 합니다.

## 패키지별 필드

| 패키지 | 자격 증명 | 설정되는 필드 |
|---|---|---|
| `core/oauth/binary/claudecode` | 없음(로그인된 `claude` CLI 사용) | `FiveHour` / `Week` = `claude -p /usage`의 `Current session` / `Current week (all models)` 비율에 대한 `100 -` |
| `core/oauth/binary/agy` | `Model`(로그인된 `agy` CLI 사용) | `FiveHour` / `Week` = `agy -p /usage`의 `Five Hour Limit Remaining` / `Weekly Limit Remaining`. `Model`의 할당량 그룹에서 읽으며, `gemini*` 모델은 `Gemini Models`, 그 외는 `Claude and GPT models` |
| `core/oauth/codex` | `APIKey`, 선택적 `AccountID` | `FiveHour` / `Week` = primary / secondary rate-limit 윈도의 `100 - used_percent` |
| `core/grok` | `APIKey`(OAuth 액세스 토큰. xAI console API 키는 허용되지 않음) | `Total` = 남은 크레딧 비율 |
| `core/oauth/copilot` | `Token` | `Total` = `chat`의 `percent_remaining`, chat entitlement가 0이면 `premium_interactions`의 값 |
| `core/api_key/openrouter` | `APIKey` | `Balance` = `total_credits - total_usage` |
| `core/api_key/deepseek` | `APIKey` | `Balance` = 첫 번째 `balance_infos[].total_balance` |

각 Go 패키지 이름은 경로의 마지막 요소(`claudecode`, `agy`, `codex`, `grok`, `copilot`, `openrouter`, `deepseek`)입니다. 자격 증명이 없으면 요청을 보내기 전에 오류를 반환합니다. `claudecode.Usage`는 CLI가 없거나 출력에 구독 한도가 없으면 오류를 반환합니다. `agy.Usage`는 `Model`이 없으면 `[Invalid] agy: Usage: Model is required to pick the quota group`을, `agy`가 `PATH`에 없으면 `[Not found]`를, 출력에 해당 그룹의 한도 중 하나라도 없으면 `[Upstream]`을 반환합니다. `core/ollamaCloud`의 `Usage`는 v0.9.3에서 제거되었으며, [제거된 API](/ko/api-reference-removed)를 참고하십시오.

## 예제

```go
remaining, err := codex.Usage(ctx, llmrouter.Config{APIKey: token.AccessToken, AccountID: token.AccountID})
if err != nil {
	return err
}
if remaining.FiveHour != nil && remaining.Week != nil {
	fmt.Printf("5h: %.0f%% left, week: %.0f%% left\n", *remaining.FiveHour, *remaining.Week)
}
```

## 관련 문서

- [사용량 정규화](/ko/core-concepts-usage): 요청별 토큰 카운터
- [인터페이스와 라우터](/ko/api-reference#공급자-패키지): 패키지별 export
