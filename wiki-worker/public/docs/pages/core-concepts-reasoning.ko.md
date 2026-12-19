# 추론 수준

여섯 가지 `llmrouter.Reasoning` 수준이 각 공급사에 어떻게 매핑되는지, 그리고 모델이 해당 수준을 지원하지 못할 때 어떻게 되는지 설명합니다.

## 수준

각 수준은 공급사 고유의 메커니즘에 매핑됩니다: Claude의 thinking budget(4.5 / 4.1) 또는 adaptive-thinking effort(최신 모델), Gemini의 thinking config, OpenAI의 reasoning effort.

| 수준 | 문자열 | 별칭 |
|---|---|---|
| `ReasoningNone` | `none` | — |
| `ReasoningLow` | `low` | `minimal` |
| `ReasoningMedium` | `medium`(기본값) | — |
| `ReasoningHigh` | `high` | — |
| `ReasoningXHigh` | `xhigh` | `extra` |
| `ReasoningMax` | `max` | `ultra` |

## 모델 범위로 클램핑

모델의 범위를 벗어난 요청은 거부되지 않고, 가장 가까운 유효 값으로 클램핑(clamping)된 뒤 debug 레벨로 기록됩니다. `ReasoningAgent`를 구현하는 모든 어댑터는 이미 `Send` 내부에서 이를 수행하므로, `ClampReasoning`은 실제 적용될 수준을 미리 알고 싶을 때만 직접 호출하면 됩니다.

```go
if limited, ok := agent.(llmrouter.ReasoningAgent); ok {
	low, high := limited.ReasoningLimits()
	reasoning = llmrouter.ClampReasoning(reasoning, low, high, "openai", "gpt-5.1")
}
```

`cloudflare`, `compat`은 수준을 무시합니다. `claude-code`는 이를 effort로 CLI에 전달하며 `none`은 `low`로 보냅니다. `agy`도 같은 방식으로 매핑한 뒤 모델이 공개하는 가장 가까운 effort를 보내며, variant가 없는 모델에는 effort를 보내지 않습니다([Antigravity CLI](/ko/core-concepts-agy#추론과-출력-매핑) 참고).

호출자는 보통 여러 모델에 공유되는 설정 하나를 가지고 있으므로, 실패보다 클램핑이 낫습니다. 상한이 낮은 모델을 그 상한에서 실행하는 편이 요청 전체를 실패시키는 것보다 호출자의 의도에 더 가깝습니다.

## Claude 모델 범위

`claude`는 모델 ID로 범위와 `none` 동작을 결정합니다.

| 모델 ID에 포함된 문자열 | 범위 | `none`일 때 전송되는 내용 |
|---|---|---|
| `-4-5`, `-4-1` | `none`–`high`(thinking budget) | thinking 없음, `temperature` 0.3(`TEMPERATURE_LOW`) |
| `opus-5` | `low`–`max` | 전송되지 않음. `none`은 `low`로 클램핑 |
| `sonnet-5` | `none`–`max` | `thinking: {"type": "between_tools"}` |
| `fable`, `mythos` | `none`–`max` | `thinking` 필드 없음 |
| 그 외 모든 ID | `none`–`max` | `thinking: {"type": "disabled"}` |

## Gemini와 DeepSeek 범위

`gemini`는 모델 ID로 범위를 정하며, 범위를 넘는 수준은 상한으로 조정합니다:

| 모델 ID | 범위 | 전송 방식 |
|---|---|---|
| `gemini-3*`, `gemini-4*`, `*-latest` | `low`–`high` | `thinkingConfig.thinkingLevel` |
| `gemini-2.5-*` | `none`–`high` | `thinkingConfig.thinkingBudget`: 0(`2.5-pro`는 128) / 1024 / 8192 / 16384 |
| 그 밖의 모델 | `none`만 | `thinkingConfig` 없음 |

`deepseek`는 `none`부터 `max`까지 받으며 수준을 `reasoning_effort`로 보냅니다.

## 관련 문서

- [Fast 모드](/ko/core-concepts-fast-mode): 요청별로 조정하는 또 하나의 설정
- [추론과 모드 심볼](/ko/api-reference-reasoning): 시그니처
