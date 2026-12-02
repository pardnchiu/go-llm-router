# Interfaces and Router

The Agent interfaces, the `router` factory, and what each provider package exports. Types live in `github.com/pardnchiu/go-llm-router/core`, which declares package `llmrouter`; the factory lives in `core/router`.

## Interfaces

```go
type Agent interface {
	Name() string
	Send(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (*Output, int, error)
}

type StreamAgent interface {
	SendStream(ctx context.Context, messages []Message, toolDefs []Tool, reasoning Reasoning, mode Mode) (<-chan StreamEvent, error)
}

type ReasoningAgent interface {
	ReasoningLimits() (min, max Reasoning)
}

type ImageAgent interface {
	GenerateImage(ctx context.Context, prompt string, opts ImageOptions) (*ImageResult, error)
}

type STTAgent interface {
	Transcribe(ctx context.Context, audio []byte, opts STTOptions) (*STTResult, error)
}

type TTSAgent interface {
	Speak(ctx context.Context, text string, opts TTSOptions) (*TTSResult, error)
}

type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}
```

## router

| Symbol | Signature | Description |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name` is `provider@model`; `EnableBinary` / `StateDir` apply to `claude-code@` and `agy@` only |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | Builds the agent for the prefix; an unknown prefix containing `@` becomes `compat[<prefix>]@<model>` |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | Builds a decision agent for `typesafe@` or `openrouter@` from `Name` and `APIKey`; any other prefix returns `[Invalid] router.NewDecision: ...` |

## Provider names

`core` declares one constant per provider prefix, without the trailing `@`. Build a name as `llmrouter.PROVIDER_GEMINI + "@" + model`; `Providers()` returns every chat prefix except `compat`, grouped CLI (`claude-code`, `agy`) → OAuth (`codex`, `grok`, `copilot`) → API key (`claude`, `openai`, `gemini`, `xai`, `openrouter`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `cloudflare`), so `typesafe` is not in it.

| Constant | Value |
|---|---|
| `PROVIDER_CLAUDE_CODE` | `claude-code` |
| `PROVIDER_AGY` | `agy` |
| `PROVIDER_CODEX` | `codex` |
| `PROVIDER_GROK` | `grok` (xAI OAuth subscription) |
| `PROVIDER_COPILOT` | `copilot` |
| `PROVIDER_CLAUDE` | `claude` |
| `PROVIDER_OPENAI` | `openai` |
| `PROVIDER_GEMINI` | `gemini` |
| `PROVIDER_XAI` | `xai` (xAI API key) |
| `PROVIDER_OPENROUTER` | `openrouter` |
| `PROVIDER_DEEPSEEK` | `deepseek` |
| `PROVIDER_MISTRAL` | `mistral` |
| `PROVIDER_NVIDIA` | `nvidia` |
| `PROVIDER_OLLAMA_CLOUD` | `ollama-cloud` |
| `PROVIDER_CLOUDFLARE` | `cloudflare` |
| `PROVIDER_COMPAT` | `compat` |
| `PROVIDER_TYPESAFE` | `typesafe` (decisions only, through `router.NewDecision`) |

## Provider packages

Every provider package exposes `New(llmrouter.Config) (*Agent, error)`, `(*Agent).Name()`, and `Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)`. `core/api_key/compat` has no `Models`; `claudecode.Models`, `agy.Models`, and `typesafe.Models` take `(ctx, llmrouter.Config)` with no filter. `core/api_key/typesafe` is decision-only: its `Agent` has `Name` and `Decide` but no `Send`. `core/grok` serves two prefixes: `grok.New` with `Token` (`*llmrouter.GrokToken`) reports `grok@<model>`, otherwise it requires `APIKey` and reports `xai@<model>`; both call the same xAI API and differ only in the `Authorization` header.

| Package | Prefix | Additional exports |
|---|---|---|
| `core/oauth/binary/claudecode` | `claude-code@` | `Usage`, `CheckBinary`, `Is` |
| `core/oauth/binary/agy` | `agy@` | `Usage`, `CheckBinary`, `Is`; `QUOTA_*` labels of the `agy -p /usage` table |
| `core/oauth/codex` | `codex@` | `Usage` |
| `core/grok` | `grok@` (`Token`) / `xai@` (`APIKey`) | `Usage`, `SupportsXSearch` |
| `core/oauth/copilot` | `copilot@` | `Usage`, `ModelInfos` |
| `core/api_key/claude` | `claude@` | Messages API wire types `Output`, `Content` |
| `core/api_key/openai` | `openai@` | `ImageInput`, `ReadImageStream`, `ImageInstructions` |
| `core/api_key/gemini` | `gemini@` | `ModelInfos`; `:generateContent` wire types `Content`, `Part`, `InlineData`, `FunctionCall`, `FunctionResponse`, `Output` |
| `core/api_key/openrouter` | `openrouter@` | `Usage`; `(*Agent).Decide` |
| `core/api_key/deepseek` | `deepseek@` | `Usage` |
| `core/api_key/mistral` | `mistral@` | `ModelInfos` |
| `core/api_key/nvidia` | `nvidia@` | — |
| `core/api_key/ollamacloud` | `ollama-cloud@` | — |
| `core/api_key/cloudflare` | `cloudflare@` | — |
| `core/api_key/compat` | `compat@` / `compat[name]@` | — |
| `core/api_key/typesafe` | `typesafe@` (via `router.NewDecision`) | `(*Agent).Decide` |

`core/oauth/binary/agy` also exports the constants it uses to drive the CLI:

| Constant | Value | Meaning |
|---|---|---|
| `AGENT_PLAIN` / `AGENT_TOOL` | `go-llm-router-plain` / `go-llm-router-tool` | Custom agent names written to the temp workspace and passed to `--agent` (without / with tool definitions) |
| `IDLE_TIMEOUT` / `REAP_INTERVAL` | `15 * time.Minute` / `time.Minute` | An idle per-session process is reaped after `IDLE_TIMEOUT`; the reaper checks every `REAP_INTERVAL` |
| `STDERR_LIMIT` / `MAX_OUTPUT_LINE` | `8 << 10` / `64 << 20` | Bytes of CLI stderr kept for error messages / longest stream-json line accepted |
| `STATUS_SUCCESS` | `SUCCESS` | `result.status` of a successful turn; any other status becomes an `[Upstream]` error |
| `STEP_STATE_DONE` / `EVENT_STEP_UPDATE` / `EVENT_RESULT` | `DONE` / `step_update` / `result` | stream-json event names; usage is summed from `step_update` events in state `DONE`, and `result` ends the turn |
| `QUOTA_GROUP_GEMINI` / `QUOTA_GROUP_OTHER` | `Gemini Models` / `Claude and GPT models` | `agy -p /usage` quota group; `Usage` picks the Gemini group for `gemini*` models |
| `QUOTA_FIVE_HOUR` / `QUOTA_WEEK` | `Five Hour Limit Remaining` / `Weekly Limit Remaining` | Rows read into `UsageRemaining.FiveHour` / `Week` |

Each Go package name is the last path element (`claudecode`, `agy`, `codex`, `grok`, `copilot`, `ollamacloud`, `openrouter`, ...), so none needs an import alias.

## Shared wire helpers

Packages without a prefix that several adapters import.

| Package | Used by | Exports |
|---|---|---|
| `core/oauth/copilot/response` (package `response`; import alias `oauthcopilotresponse`) | `openai`, `codex`, `copilot`, `grok` / `xai` | `ConvertInput`, `ConvertTools`, `ConvertOutput`; Responses API wire types `Output`, `ToolCall` |
| `core/oauth/binary/texttool` | `claude-code`, `agy` | Text tool-call protocol for CLI-wrapping providers: `ParseReply`, `ErrEmptyReply`, `SplitSystem`, `SpecOf`, `RenderTools`, `Fingerprint`, `Fingerprints`, `ToolNames`, `AnswerIndex`, `AnswerText`, `ContentText`, `Writer`, `WriteInitial`, `WriteMessages`, `BasePrompt`, `ProtocolPrompt`, `DEFAULT_TOOL` |

`core/grok` always requests a stream from `https://api.x.ai/v1/responses`, so its non-streaming `Send` reads the SSE body and returns one assembled `Output`. With at least one function tool and a model for which `grok.SupportsXSearch(model)` is true (`grok-*` models except `imagine`), the request appends `{"type":"x_search"}`. The body builder and SSE parser are internal to the package.

## Related

- [Agent Contract](/core-concepts): why capabilities are separate interfaces
