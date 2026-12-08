# 판정 타입

판정 요청과 결과 타입, 공유 요청 빌더와 응답 디코더, 각 공급자가 호출하는 엔드포인트를 정리합니다.

## 인터페이스

```go
type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}
```

`*typesafe.Agent`와 `*openrouter.Agent`가 구현합니다.

## 질문

```go
type DecisionType string

const (
	DecisionNoul   DecisionType = "noul"
	DecisionChoice DecisionType = "choice"
	DecisionScore  DecisionType = "score"
)

type DecisionQuestion struct {
	Type         DecisionType
	Instructions any
	Criteria     any
}
```

## 결과

```go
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

| 필드 | 설정 대상 | 와이어 필드 |
|---|---|---|
| `Noul` | `noul` | `answers.<name>.noul` |
| `Choice` | `choice` | `answers.<name>.choice` |
| `Score` | `score` | `answers.<name>.score` |
| `Confidence` | `choice`, `score` | `answers.<name>.confidence` |
| `Probabilities` | `choice`(옵션별), `score`(수준 인덱스별) | `answers.<name>.probabilities` |
| `Legend` | `score` | `answers.<name>.legend` |
| `Usage.Input` / `Usage.Output` | 전체 | `usage.input_tokens` / `usage.output_tokens` |
| `Usage.CacheRead` | `openrouter`만 | `usage.input_tokens_details.cached_tokens` |

## 공유 헬퍼

두 어댑터(adapter) 모두 `core`의 같은 함수로 요청을 만들고 응답을 디코딩합니다.

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `DecisionBody` | `func(model string, state any, questions map[string]DecisionQuestion) (map[string]any, error)` | 검증 후 `{model, state, questions}`를 반환합니다. nil인 `Instructions` / `Criteria`는 생략합니다. 모델이 비었거나, `state`가 nil이거나, `questions`가 비었거나, 알 수 없는 `Type`이면 `[Invalid] decision...`을 반환합니다 |
| `DecisionResponse` | `struct` | 두 업스트림 응답의 와이어 형태: `model`, `answers`, `usage` |
| `(DecisionResponse).Result` | `func(label string) (*DecisionResult, error)` | `DecisionResult`로 변환합니다. `answers`가 비어 있으면 `[Upstream] <label>: response has no answers`를 반환합니다 |
| `HTTPErrorLabel` | `func(code int, err error) string` | HTTP 실패에 대한 오류 레이블, 아래 참조 |

## HTTPErrorLabel

어댑터는 모든 업스트림 오류 앞에 이 레이블을 붙이므로, 호출자는 범주에 따라 분기할 수 있습니다.

| 조건 | 레이블 |
|---|---|
| `err`가 `context.Canceled`를 감쌈 | `Canceled` |
| `err`가 `context.DeadlineExceeded`를 감쌈 | `Timeout` |
| `code == 0`(응답 없음) | `Unavailable` |
| 400, 415, 422 | `Invalid` |
| 401, 403 | `Denied` |
| 402, 413 | `Limit` |
| 404 | `Not found` |
| 409 | `Conflict` |
| 408, 504, 524 | `Timeout` |
| 429, 503, 529 | `Unavailable` |
| 그 밖의 경우(본문 디코딩에 실패한 200 포함) | `Upstream` |

## 공급자별 엔드포인트

| 공급자 | 패키지 | 엔드포인트 | 헤더 |
|---|---|---|---|
| `typesafe` | `core/api_key/typesafe` | `POST https://api.typesafe.ai/v1/systemone` | `Authorization: Bearer <APIKey>` |
| `openrouter` | `core/api_key/openrouter` | `POST https://openrouter.ai/api/alpha/decisions` | OpenRouter 채팅과 같은 헤더 |

## core/api_key/typesafe

| 심볼 | 시그니처 | 설명 |
|---|---|---|
| `Agent` | `struct` | 판정 전용 agent; `Send`가 없으며 `llmrouter.Agent`가 아닙니다 |
| `New` | `func(config llmrouter.Config) (*Agent, error)` | `Model`과 `APIKey`를 사용합니다. `APIKey`가 비어 있으면 `[Denied] typesafe.New: APIKey is required`를 반환합니다 |
| `(*Agent).Name` | `func() string` | `typesafe@<model>` |
| `(*Agent).Decide` | `DecisionAgent` | `/v1/systemone`을 호출합니다 |
| `Models` | `func(ctx context.Context, config llmrouter.Config) ([]string, error)` | `GET /v1/models`의 이름, 15초 타임아웃; `ModelFilter`는 받지 않습니다 |

## 관련 문서

- [판정 질의](/ko/core-concepts-decisions): 질문 타입, 공급자별 규칙, 예시
- [인터페이스와 라우터](/ko/api-reference): `router.NewDecision`과 `PROVIDER_TYPESAFE`
