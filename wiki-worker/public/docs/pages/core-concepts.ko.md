# Agent 계약

`Agent`는 모든 공급자가 구현하는 유일한 인터페이스이며, 그 밖의 모든 기능은 타입 단언(type assertion)으로 접근합니다.

## Agent 인터페이스

```go
type Agent interface {
	Name() string
	Send(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (*Output, int, error)
}
```

`Send`는 두 번째 반환값으로 업스트림 HTTP 상태를 돌려주므로, 호출자는 오류 문자열이 아닌 상태 코드로 분기합니다.

## 선택적 기능

해당 기능이 없는 agent는 타입 단언에 실패합니다.

| 선택적 인터페이스 | 메서드 | 구현하는 공급자 |
|---|---|---|
| `StreamAgent` | `SendStream` | `claude-code`와 `agy`를 제외한 모든 공급자. `cloudflare`는 항상 `ErrStreamUnsupported`를 반환 |
| `ReasoningAgent` | `ReasoningLimits` | `deepseek`, `cloudflare`, `compat`, `claude-code`, `agy`를 제외한 모든 공급자 |
| `ImageAgent` | `GenerateImage` | `openai`, `codex`, `gemini`, `xai`, `grok`, `openrouter` |
| `STTAgent` | `Transcribe` | `openai`, `gemini`, `openrouter` |
| `TTSAgent` | `Speak` | `openai`, `gemini`, `openrouter` |
| `DecisionAgent` | `Decide` | `openrouter`. `router.NewDecision`으로 만든 `typesafe` agent는 이 인터페이스만 구현 |

## 플래그 대신 인터페이스를 쓰는 이유

기능 차이를 타입 시스템에 두기 위해 이렇게 나눴습니다. 타입 단언 하나로 "이 agent가 할 수 있는가"에 답할 수 있으며, 공급사 기능 조회 테이블을 수동으로 관리할 필요가 없습니다.

## 관련 문서

- [모델 라우팅](/ko/core-concepts-routing): `router.New`가 어댑터를 고르는 방식
- [인터페이스와 라우터](/ko/api-reference): 전체 인터페이스 시그니처
- [판정 질의](/ko/core-concepts-decisions): `DecisionAgent`를 통한 타입 지정 질문
