# Temperature Override

How a request picks its sampling temperature through `context` and which providers honor it.

## Default value

Every provider that sends `temperature` sends `TEMPERATURE_LOW` (0.3) unless the context overrides it. A field is present only where the model accepts it:

| Provider | `temperature` is sent when |
|---|---|
| `openai`, `copilot`, `deepseek` | `SupportTemperature` reports the model accepts it (Chat Completions body) |
| `mistral`, `nvidia`, `ollama-cloud`, `openrouter`, `compat` | always |
| `claude` | `-4-5` / `-4-1` models at reasoning `none` (no thinking) |
| `gemini` | thinking-budget models (`gemini-2.5-*`) and models without thinking, inside `generationConfig` |
| `codex`, `xai`, `grok`, `claude-code`, `agy` | never |

## Overriding per request

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

| Level | Effect |
|---|---|
| `TemperatureNone` | removes `temperature` so the vendor default applies |
| `TemperatureLow` | `TEMPERATURE_LOW` (0.3) |
| `TemperatureMedium` | `TEMPERATURE_MEDIUM` (0.7) |
| `TemperatureHigh` | `TEMPERATURE_HIGH` (0.9) |

- The override only rewrites a body that already carries `temperature`; it never adds the field, so a model that rejects `temperature` keeps working.
- Without `WithTemperature` the default stays at 0.3.
- `Send` and `SendStream` both apply it.

## Related

- [Reasoning Levels](/core-concepts-reasoning): which `claude` and `gemini` reasoning paths send `temperature`
- [Helpers](/api-reference-helpers#temperature): signatures
