# temperature 재정의

요청이 `context`로 샘플링 temperature를 지정하는 방법과 이를 반영하는 공급자입니다.

## 기본값

`temperature`를 보내는 공급자는 context에서 재정의하지 않으면 `TEMPERATURE_LOW`(0.3)를 보냅니다. 필드는 모델이 받을 때만 포함됩니다:

| 공급자 | `temperature`를 보내는 조건 |
|---|---|
| `openai`, `copilot`, `deepseek` | `SupportTemperature`가 모델이 받는다고 판단할 때(Chat Completions 본문) |
| `mistral`, `nvidia`, `ollama-cloud`, `openrouter`, `compat` | 항상 |
| `claude` | `-4-5` / `-4-1` 모델에서 추론 수준이 `none`(thinking 없음)일 때 |
| `gemini` | thinking budget 모델(`gemini-2.5-*`)과 추론하지 않는 모델, `generationConfig` 안에 |
| `codex`, `xai`, `grok`, `claude-code`, `agy` | 보내지 않음 |

## 요청별 재정의

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

| 수준 | 효과 |
|---|---|
| `TemperatureNone` | `temperature`를 제거해 벤더 기본값을 사용 |
| `TemperatureLow` | `TEMPERATURE_LOW`(0.3) |
| `TemperatureMedium` | `TEMPERATURE_MEDIUM`(0.7) |
| `TemperatureHigh` | `TEMPERATURE_HIGH`(0.9) |

- 재정의는 이미 `temperature`가 있는 본문만 바꾸고 필드를 추가하지 않으므로, `temperature`를 거부하는 모델은 그대로 동작합니다.
- `WithTemperature`를 쓰지 않으면 0.3이 유지됩니다.
- `Send`와 `SendStream` 모두에 적용됩니다.

## 관련 문서

- [추론 수준](/ko/core-concepts-reasoning): `claude`와 `gemini`의 어떤 추론 경로가 `temperature`를 보내는지
- [헬퍼](/ko/api-reference-helpers#temperature): 시그니처
