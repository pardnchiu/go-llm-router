# Reasoning Levels

How the six `llmrouter.Reasoning` levels map onto each vendor and what happens when a model cannot honor one.

## Levels

The levels map onto each vendor's own mechanism: Claude's thinking budget (4.5 / 4.1) or adaptive-thinking effort (newer models), Gemini's thinking config, OpenAI's reasoning effort.

| Level | String | Alias |
|---|---|---|
| `ReasoningNone` | `none` | — |
| `ReasoningLow` | `low` | `minimal` |
| `ReasoningMedium` | `medium` (default) | — |
| `ReasoningHigh` | `high` | — |
| `ReasoningXHigh` | `xhigh` | `extra` |
| `ReasoningMax` | `max` | `ultra` |

## Clamping to the model's range

A request outside a model's range is not rejected; it is clamped to the nearest legal value and logged at debug level. Every adapter implementing `ReasoningAgent` already does this inside `Send`; call `ClampReasoning` yourself only to learn the effective level up front:

```go
if limited, ok := agent.(llmrouter.ReasoningAgent); ok {
	low, high := limited.ReasoningLimits()
	reasoning = llmrouter.ClampReasoning(reasoning, low, high, "openai", "gpt-5.1")
}
```

`cloudflare` and `compat` ignore the level; `claude-code` passes it to the CLI as an effort and sends `none` as `low`; `agy` maps it the same way, then sends the nearest effort the model publishes, or no effort for a model without variants (see [Antigravity CLI](/core-concepts-agy#reasoning-and-output-mapping)).

Clamping beats failing because the caller usually holds one setting shared across models; letting a lower-ceiling model run at its ceiling is closer to what the caller meant than failing the whole request.

## Claude model ranges

`claude` picks the range and the `none` behavior from the model ID:

| Model ID contains | Range | Sent for `none` |
|---|---|---|
| `-4-5`, `-4-1` | `none`–`high` (thinking budget) | no thinking, `temperature` 0.3 (`TEMPERATURE_LOW`) |
| `opus-5` | `low`–`max` | never sent; `none` clamps to `low` |
| `sonnet-5` | `none`–`max` | `thinking: {"type": "between_tools"}` |
| `fable`, `mythos` | `none`–`max` | no `thinking` field |
| any other ID | `none`–`max` | `thinking: {"type": "disabled"}` |

## Gemini and DeepSeek ranges

`gemini` picks the range from the model ID; levels above the range clamp to its top:

| Model ID | Range | Sent as |
|---|---|---|
| `gemini-3*`, `gemini-4*`, `*-latest` | `low`–`high` | `thinkingConfig.thinkingLevel` |
| `gemini-2.5-*` | `none`–`high` | `thinkingConfig.thinkingBudget`: 0 (128 on `2.5-pro`) / 1024 / 8192 / 16384 |
| other models | `none` only | no `thinkingConfig` |

`deepseek` accepts `none` through `max` and sends the level as `reasoning_effort`.

## Related

- [Fast Mode](/core-concepts-fast-mode): the other per-request knob
- [Reasoning and Modes](/api-reference-reasoning): signatures
