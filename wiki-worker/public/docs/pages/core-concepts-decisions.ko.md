# 판정 질의

텍스트 한 조각에 대해 모델에 타입이 지정된 질문을 하고, 질문마다 확률 가중된 답변 하나를 돌려받는 방법을 설명합니다.

## 판정 agent 선택

판정(decision) 호출은 `state`(판정할 콘텐츠)와 이름이 붙은 질문 집합을 보내고, 생성된 텍스트 대신 구조화된 답변을 돌려받습니다. 두 공급자가 이를 제공하며, 둘 다 `router.NewDecision`으로 생성합니다.

| 이름 | 업스트림 | 모델 예시 |
|---|---|---|
| `typesafe@<model>` | `POST https://api.typesafe.ai/v1/systemone` | `typesafe@jev-latest` |
| `openrouter@<model>` | `POST https://openrouter.ai/api/alpha/decisions` | `openrouter@typesafe/jev-1.13` |

```go
agent, err := router.NewDecision(router.Config{Name: "typesafe@jev-latest", APIKey: key})
```

`router.NewDecision`은 이 두 접두사만 받으며, 다른 접두사는 `[Invalid] router.NewDecision: ...`을 반환합니다. `router.New`로 만든 `openrouter` 채팅 agent도 `llmrouter.DecisionAgent`를 구현하므로, 두 번 생성하는 대신 기존 OpenRouter agent를 타입 단언할 수 있습니다.

```go
decider, ok := agent.(llmrouter.DecisionAgent)
```

## 질문하기

```go
result, err := agent.Decide(ctx,
	"Our API started returning 500 errors 20 minutes ago and we cannot process orders.",
	map[string]llmrouter.DecisionQuestion{
		"department": {
			Type:         llmrouter.DecisionChoice,
			Instructions: "Which team should handle this",
			Criteria: map[string]string{
				"billing":   "Payment or subscription issues",
				"technical": "Bugs or integration problems",
				"sales":     "Pricing or account questions",
			},
		},
		"frustration": {
			Type:         llmrouter.DecisionScore,
			Instructions: "How frustrated the customer appears",
			Criteria:     []string{"Calm, just stating facts", "Frustrated but civil", "Very angry"},
		},
		"is_urgent": {
			Type:         llmrouter.DecisionNoul,
			Instructions: "The message conveys urgency or time-sensitivity",
		},
	})
if err != nil {
	return err
}
fmt.Println(result.Answers["department"].Choice, result.Answers["is_urgent"].Noul)
```

`state`는 JSON으로 인코딩할 수 있는 어떤 값이든 됩니다. 문자열, 관련 필드의 map, slice 모두 가능합니다. 질문 이름은 호출자가 정하며 `result.Answers`의 키로 돌아옵니다.

## 질문 타입

| `Type` | `Criteria` | 답변 필드 |
|---|---|---|
| `DecisionNoul` | 선택; 무엇이 예이고 무엇이 아니오인지 설명하는 `map[string]string{"true": ..., "false": ...}` | 0–1 범위의 `Noul`: 1에 가까우면 true, 0에 가까우면 false, 0.5 근처는 불확실 |
| `DecisionChoice` | 필수; 옵션 이름 → 설명의 map(설명이 비어 있으면 이름만으로 판정) | `Choice`(확률이 가장 높은 옵션), `Confidence`, 옵션별 `Probabilities` |
| `DecisionScore` | 필수; 순서가 있는 수준의 slice, 인덱스 0이 첫 번째 | `Score`(확률 가중 수준, 소수일 수 있음), `Confidence`, `Legend`(수준 인덱스 → criteria), 수준별 `Probabilities` |

`Instructions`와 `Criteria`는 `any` 타입이며 작성한 그대로 전송되므로 문자열, map, slice 모두 사용할 수 있습니다. noul 답변에는 신뢰도가 없으므로 `Confidence`는 포인터입니다.

## 두 공급자 모두에서 동작하는 질문 작성

두 공급자는 같은 요청 형태를 받지만 검증 방식이 다릅니다.

| 규칙 | `typesafe` | `openrouter` |
|---|---|---|
| 모든 질문의 `Instructions` | 선택 | 필수 |
| noul `Criteria` | `true`와 `false` 각각 선택 | 지정할 경우 두 키 모두 필수 |
| score 수준 | 1–10 | 1 이상 |
| choice 옵션 | 1–255 | 1 이상 |
| `result.Usage.CacheRead` | 항상 0 | 캐시된 입력 토큰 |
| `result.Model` | 구체적인 버전, 예: `jev-1.13.0` | 구체적인 버전, 예: `typesafe/jev-1.13-20260917` |

모든 질문에 `Instructions`를 주고, noul `Criteria`는 두 키를 모두 보내거나 아예 보내지 않으며, score를 10단계 이내로 유지하면 하나의 `questions` map을 어느 공급자에서든 그대로 실행할 수 있습니다.

## 오류

`Decide`는 요청을 보내기 전에 검사합니다. 모델이 비어 있거나, `state`가 nil이거나, `questions` map이 비어 있거나, `Type`이 `noul` / `choice` / `score`가 아니면 네트워크 호출 없이 `[Invalid] decision...`을 반환합니다. 업스트림 실패는 `HTTPErrorLabel`로 레이블이 붙고 업스트림 본문을 유지합니다.

```text
[Denied] typesafe systemone: HTTP 401: {"detail":{"error_type":"authentication_error",...}}
[Denied] openrouter decisions: HTTP 401: {"error":{"message":"Missing Authentication header","code":401}}
[Canceled] typesafe systemone: failed to send: ... context canceled
```

답변이 하나도 없는 200 응답은 `[Upstream] <label>: response has no answers`를 반환합니다.

## 판정 모델 나열

```go
names, err := typesafe.Models(ctx, llmrouter.Config{APIKey: key})
ids, err := openrouter.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{DecisionOnly: true})
```

`typesafe.Models`는 `GET /v1/models`의 모델 이름과 별칭을 반환하고, `DecisionOnly`를 지정한 `openrouter.Models`는 `/api/v1/models?output_modalities=decisions`를 읽습니다.

## 관련 문서

- [판정 타입](/ko/api-reference-decisions): 모든 타입, 필드, 와이어 매핑
- [모델 필터](/ko/core-concepts-model-filters): 다른 플래그와 함께 보는 `DecisionOnly`
- [공급자 자격 증명](/ko/configuration): `typesafe@`의 API 키
