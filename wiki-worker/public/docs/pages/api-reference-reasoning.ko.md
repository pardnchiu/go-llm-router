# 추론과 모드

요청마다 추론 강도(reasoning effort)와 서비스 티어를 설정하는 상수와 함수입니다.

## 추론

| 심볼 | 시그니처 |
|---|---|
| `Reasoning` 상수 | `ReasoningNone`, `ReasoningLow`, `ReasoningMedium`, `ReasoningHigh`, `ReasoningXHigh`, `ReasoningMax`; `ReasoningDefault = ReasoningMedium` |
| `(Reasoning).String` | `func() string` |
| `ParseReasoning` | `func(s string) (Reasoning, bool)`; 별칭 `minimal` / `extra` / `ultra` |
| `ClampReasoning` | `func(r, lo, hi Reasoning, provider, model string) Reasoning` |
| `OpenAIEffortRange` | `func(model string) (low, high Reasoning)` |

## 모드

| 심볼 | 시그니처 |
|---|---|
| `Mode` 상수 | `ModeDefault`, `ModeFast` |
| `(Mode).String` | `func() string` |
| `ParseMode` | `func(s string) (Mode, bool)` |
| `SupportFast` | `func(providerName, model string) bool` |
| `WarnFastDowngrade` | `func(providerName, model, tier string)` |

## 관련 문서

- [추론 수준](/ko/core-concepts-reasoning)
- [Fast 모드](/ko/core-concepts-fast-mode)
