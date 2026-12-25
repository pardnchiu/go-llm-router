# go-llm-router - Documentation

Last updated: 2026-12-25

> Back to [README](../README.md)

## Table of Contents

- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Usage](#usage)
- [API Reference](#api-reference)

## Prerequisites

- Go 1.25 or higher
- `github.com/pardnchiu/go-pkg` v0.13.14 (the only direct dependency, pulled in by `go get`)
- At least one provider credential:
  - Key-based: Anthropic, OpenAI, Gemini, xAI, DeepSeek, Mistral, NVIDIA, Ollama Cloud, OpenRouter, Cloudflare Workers AI
  - OAuth-based: a GitHub Copilot subscription, a ChatGPT (Codex) account, a Grok account
  - Any self-hosted or third-party OpenAI-compatible endpoint (`compat`)
  - A Claude Code subscription with the `claude` CLI installed and logged in (`claude-code`)
  - An Antigravity subscription with the `agy` CLI installed and logged in (`agy`)
- macOS Keychain or Linux `secret-tool` (OAuth providers only; tokens are stored through `go-pkg/filesystem/keychain`)

## Installation

### As a module dependency

```bash
go get github.com/pardnchiu/go-llm-router
```

### From source

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

### Upgrading from v0.10.x

v1.0.0 moves packages by how they authenticate and renames a few identifiers; update imports and stored provider names:

- API-key providers: `core/<name>` → `core/api_key/<name>` (`ollamaCloud` / `openRouter` directories are now `ollamacloud` / `openrouter`)
- `core/claudeCode` → `core/oauth/binary/claudecode`; `core/copilot` → `core/oauth/copilot` (`copilot/response` is now package `response`); `core/openaiCodex` → `core/oauth/codex` (package `codex`)
- OAuth login flows: `core/oauth/{codex,copilot,grok}` → `core/oauth/login/{codex,copilot,grok}`, packages renamed to `codex` / `copilot` / `grok`
- `core/grokOauth` and `core/xai` merged into `core/grok`; provider names `grok` (API key) → `xai` and `grok-oauth` → `grok`, `PROVIDER_GROK_OAUTH` removed; an old `grok-oauth@` name now falls through to `compat`
- `Config.EnableClaude` → `Config.EnableBinary`

## Configuration

### The library itself

The library reads no environment variables; callers pass every credential through `router.Config`. OAuth provider tokens live in the system keychain:

| Provider | Keychain key | How to obtain |
|---|---|---|
| Copilot | `COPILOT_OAUTH_TOKEN` | `core/oauth/login/copilot.LoginWithCallback` (device flow) |
| Codex | `CODEX_OAUTH_TOKEN` | `core/oauth/login/codex.LoginWithCallback` (PKCE browser authorization) |
| Grok | `GROK_OAUTH_TOKEN` | `core/oauth/login/grok.LoginWithCallback` (PKCE browser authorization) |

All three fall back to the legacy key `agenvoy.<provider>.token` on read.

`claude-code` and `agy` store no credential of their own: they drive the locally logged-in `claude` / `agy` CLI and refuse to build unless `router.Config.EnableBinary` is `true` (`New` returns `[Denied] claudecode: New: EnableBinary is required` / `[Denied] agy: New: EnableBinary is required`).

`agy` drives the CLI through its headless stream-json mode rather than ACP (`agy acp`), keeping the same packaging as `claude-code` so both CLI providers share one implementation pattern; ACP's streamed thought text has no consumer while these providers implement `Send` only.

### Application identity and User-Agent

Call `llmrouter.SetApp(name, url)` once at startup to identify your application on outbound HTTP requests:

```go
llmrouter.SetApp("my-app", "https://example.com")
```

API-key providers (`core/api_key/*`) and Grok API-key clients wrap their HTTP clients with `llmrouter.WithUserAgent`, which sets `User-Agent` to `CurrentApp().Name` when unset (default `pardnchiu/go-llm-router`). OpenRouter also reads `CurrentApp().URL` and `CurrentApp().Name` for `HTTP-Referer` and `X-Title` across `Send`, `Models`, and `Usage`. Blank names are ignored.

## Usage

### Basic: resolve an Agent and send a request

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/router"
)

func main() {
	agent, err := router.New(router.Config{
		Name:   "claude@claude-opus-5",
		APIKey: os.Getenv("ANTHROPIC_API_KEY"),
	})
	if err != nil {
		log.Fatalf("router.New: %v", err)
	}

	out, code, err := agent.Send(context.Background(),
		[]llmrouter.Message{{Role: "user", Content: "Summarize Go generics in one sentence."}},
		nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
	if err != nil {
		log.Fatalf("Send: http %d: %v", code, err)
	}
	if len(out.Choices) == 0 {
		log.Fatal("no choices returned")
	}

	fmt.Println(out.Choices[0].Message.Content)
	fmt.Printf("input=%d output=%d cache_read=%d\n",
		out.Usage.Input, out.Usage.Output, out.Usage.CacheRead)
}
```

### Streaming

`SendStream` is an optional interface obtained by type assertion; agents without streaming fail the assertion.

```go
streamAgent, ok := agent.(llmrouter.StreamAgent)
if !ok {
	return fmt.Errorf("%s does not support streaming", agent.Name())
}

events, err := streamAgent.SendStream(ctx, messages, nil, llmrouter.ReasoningHigh, llmrouter.ModeDefault)
if err != nil {
	var streamErr *llmrouter.StreamError
	if errors.As(err, &streamErr) {
		return fmt.Errorf("%s: http %d: %s", streamErr.Provider, streamErr.Code, streamErr.Body)
	}
	if errors.Is(err, llmrouter.ErrStreamUnsupported) {
		return fmt.Errorf("upstream returned a non-SSE response")
	}
	return err
}

for evt := range events {
	switch evt.Type {
	case llmrouter.StreamEventText:
		fmt.Print(evt.TextDelta)
	case llmrouter.StreamEventReasoning:
		fmt.Print(evt.ReasoningDelta)
	case llmrouter.StreamEventToolCall:
		fmt.Printf("\n[tool] %s %s\n", evt.ToolCall.Name, evt.ToolCall.Arguments)
	case llmrouter.StreamEventUsage:
		fmt.Printf("\n[usage] in=%d out=%d\n", evt.Usage.Input, evt.Usage.Output)
	case llmrouter.StreamEventError:
		return evt.Err
	case llmrouter.StreamEventDone:
		fmt.Printf("\n[done] %s\n", evt.FinishReason)
	}
}
```

Every SSE response is watched while it streams. The stream ends with a `[Timeout]` error wrapping `context.DeadlineExceeded` when three consecutive probes (first at 30 seconds, then every 10 seconds) see no data, or data without any text, reasoning, or tool-call content, or when the latest 16 KiB of output collapses into degenerate repetition. Time spent waiting on a slow consumer is not counted, and SSE keep-alive comments keep the stream alive. Isolated undecodable frames are skipped; three in a row end the stream with an `[Upstream]` error. Gemini can reason silently for minutes, so it moves its first probe to `TimeoutWait` (10 minutes) and detects dead connections with HTTP/2 pings instead (sent after 30 seconds without a frame, dropped after 20 seconds without a reply). A single frame over 64 MiB ends the stream with a `[Limit]` error; total stream length is not limited.

### Reasoning levels and fast mode

```go
reasoning, ok := llmrouter.ParseReasoning("xhigh") // none / low / medium / high / xhigh / max
if !ok {
	reasoning = llmrouter.ReasoningDefault          // medium
}

// Ask the model for its supported range; out-of-range requests are clamped
if limited, ok := agent.(llmrouter.ReasoningAgent); ok {
	low, high := limited.ReasoningLimits()
	reasoning = llmrouter.ClampReasoning(reasoning, low, high, "claude", "claude-opus-5")
}

mode := llmrouter.ModeDefault
if llmrouter.SupportFast("claude", "claude-opus-5") {
	mode = llmrouter.ModeFast
}

out, _, err := agent.Send(ctx, messages, nil, reasoning, mode)
```

### Temperature override

```go
ctx = llmrouter.WithTemperature(ctx, llmrouter.TemperatureHigh) // None / Low / Medium / High

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

Wherever a provider sends `temperature`, it defaults to `TEMPERATURE_LOW` (0.3); `claude` sends it only for `-4-5` / `-4-1` at `none`, and `gemini` only on thinking-budget or non-thinking models. `WithTemperature` overrides that value with `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` (0.3 / 0.7 / 0.9), and `TemperatureNone` drops the field. The override only touches requests that already carry `temperature`, so models that reject it (`SupportTemperature`) and providers without a temperature field (`codex`, `xai` / `grok`, `claude-code`, `agy`) are unaffected. It applies to `claude`, `compat`, `deepseek`, `gemini` (inside `generationConfig`), `mistral`, `nvidia`, `ollama-cloud`, `openai`, `openrouter`, and `copilot`, on both `Send` and `SendStream`.

### Preloading tool schemas for CLI providers

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})

out, _, err := agent.Send(ctx, messages, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`claude-code` and `agy` render tools as text: the prompt lists every tool name and inlines only the `find_tools` schema, so the model looks up the rest on demand. `WithPreloadTools` inlines the schemas of the named tools as well, matching the up-front availability of API and OAuth providers. Names absent from the request's tools are ignored, and an empty list leaves `ctx` unchanged.

### Tool calls

```go
params := json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`)

tools := []llmrouter.Tool{{
	Type: "function",
	Function: llmrouter.ToolFunction{
		Name:        "get_weather",
		Description: "Get the current weather for a city",
		Parameters:  params,
	},
}}

out, _, err := agent.Send(ctx, messages, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
if err != nil {
	return err
}
for _, call := range out.Choices[0].Message.ToolCalls {
	fmt.Println(call.Function.Name, call.Function.Arguments)
}
```

Return tool results with `Role: "tool"` plus `ToolCallID`. Gemini's `ThoughtSignature` must be echoed back verbatim or the next turn is rejected. Gemini returns `[Invalid] gemini: tool call ... arguments` / `tool ... parameters` before sending when `Arguments` or `Parameters` is malformed JSON; empty values are accepted. Claude does the same for `Arguments`: `Send` and `SendStream` return `[Invalid] claude: tool call ... arguments` when they are not a JSON object, so a history that holds such a call fails until it is corrected.

Both `xai` and `grok` append xAI's server-side `x_search` tool whenever the request already declares function tools and the model is a `grok-*` chat model (`grok.SupportsXSearch`; `imagine` models excluded); requests without tools send none. `x_search` runs on xAI's side: Grok searches X posts, users, and threads within the same request and answers from the results; search steps are dropped from `Output`, and xAI bills each search separately (one question can trigger many). There is no option to turn it off other than sending no tools.

### Multimodal input

```go
messages := []llmrouter.Message{{
	Role: "user",
	Content: []llmrouter.ContentPart{
		{Type: "text", Text: "Describe this image."},
		{Type: "image_url", ImageURL: &llmrouter.ImageURL{
			URL: llmrouter.DataURI("image/png", base64.StdEncoding.EncodeToString(raw)),
		}},
	},
}}
```

### Listing models

```go
ids, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
if err != nil {
	return err
}

// Image models only; video models never slip through
images, err := gemini.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{ImageOnly: true})

// gemini / mistral / copilot also expose ModelInfos with thinking, efforts, endpoints
infos, err := gemini.ModelInfos(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
```

### Image generation

The image model is the agent model, picked the same way as chat and TTS models. `codex` is the exception: its backend generates from the chat model itself.

```go
agent, err := router.New(router.Config{Name: "openai@gpt-image-2", APIKey: key})
if err != nil {
	return err
}

imageAgent, ok := agent.(llmrouter.ImageAgent)
if !ok {
	return fmt.Errorf("%s cannot generate images", agent.Name())
}

result, err := imageAgent.GenerateImage(ctx, "A lighthouse at dawn, watercolor", llmrouter.ImageOptions{
	AspectRatio: "16:9",
	Size:        "1k",
	Quality:     "high",
})
if err != nil {
	return err
}
os.WriteFile("out.png", mustDecode(result.B64), 0644)
```

### Speech to text and text to speech

```go
sttAgent, ok := agent.(llmrouter.STTAgent)
if !ok {
	return fmt.Errorf("%s cannot transcribe", agent.Name())
}
text, err := sttAgent.Transcribe(ctx, raw, llmrouter.STTOptions{MimeType: "audio/mp3", Language: "zh"})
if err != nil {
	return err
}

ttsAgent, ok := agent.(llmrouter.TTSAgent)
if !ok {
	return fmt.Errorf("%s cannot speak", agent.Name())
}
speech, err := ttsAgent.Speak(ctx, text.Text, llmrouter.TTSOptions{Voice: "alloy", Format: "mp3"})
if err != nil {
	return err
}
os.WriteFile("out."+strings.TrimPrefix(speech.MimeType, "audio/"), speech.Audio, 0644)
```

### Decisions

`router.NewDecision` builds a decision agent for `typesafe@` or `openrouter@`; the `openrouter` chat agent also satisfies `llmrouter.DecisionAgent`.

```go
decider, err := router.NewDecision(router.Config{Name: "typesafe@jev-latest", APIKey: key})
if err != nil {
	return err
}
result, err := decider.Decide(ctx, ticket, map[string]llmrouter.DecisionQuestion{
	"team": {
		Type:         llmrouter.DecisionChoice,
		Instructions: "Which team should own this ticket?",
		Criteria:     map[string]string{"payments": "Checkout or billing", "frontend": "Rendering or layout"},
	},
	"urgency": {
		Type:         llmrouter.DecisionScore,
		Instructions: "How urgent is this ticket?",
		Criteria:     []string{"Can wait", "This week", "Blocking revenue"},
	},
	"is_bug": {Type: llmrouter.DecisionNoul, Instructions: "Is the customer reporting a defect?"},
})
if err != nil {
	return err
}
fmt.Println(result.Answers["team"].Choice, result.Answers["urgency"].Score, result.Answers["is_bug"].Noul)
```

To run one `questions` map on both providers, give every question `Instructions`, send noul `Criteria` with both `true` and `false` or not at all, and keep scores to 10 levels: OpenRouter requires the first two, TypeSafe caps the third.

### Querying balance and quota

```go
remaining, err := openrouter.Usage(ctx, llmrouter.Config{APIKey: key})
if err != nil {
	return err
}
if remaining.Balance != nil {
	fmt.Printf("credits left: %.2f\n", *remaining.Balance)
}
```

Each provider fills only the fields it reports; unset fields stay `nil`.

### Session-scoped prompt caching

```go
ctx = llmrouter.WithSessionID(ctx, conversationID)

out, _, err := agent.Send(ctx, messages, nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

The ID is hashed into a stable UUID by `SessionUUID`, so raw conversation IDs never leave the process. A blank ID leaves `ctx` unchanged.

| Provider | Where the session UUID goes |
|---|---|
| `openai` | `prompt_cache_key` (Chat Completions and Responses) |
| `codex` | `session_id` header + `prompt_cache_key` |
| `xai` / `grok` | `prompt_cache_key` |
| `cloudflare` | `x-session-affinity` header |
| `claude-code` | Reuses one `claude` CLI process per session, model, and system prompt (raw session ID) |
| `agy` | Reuses one `agy` CLI process per session, model, and system prompt (raw session ID); with `router.Config.StateDir` set, resumes the conversation via `--conversation` after a restart |

`llmrouter.WithCacheTTL(ctx, "1h")` switches `claude-code` to the one-hour prompt cache and persists the session under `router.Config.StateDir`, so it resumes after a restart; any other value keeps the 5-minute cache. State files live in `<StateDir>/<session ID>/`; an ID that contains `/` or `\`, or is `.` or `..`, uses its `SessionUUID` as the folder name instead, so nothing is written or deleted outside `StateDir`.

### Self-hosted and third-party compatible endpoints

```go
// Explicit compat instance
agent, err := router.New(router.Config{
	Name:    "compat[lmstudio]@qwen3-30b",
	BaseURL: "http://127.0.0.1:1234/v1",
	APIKey:  "not-needed",
})

// An unknown prefix falls through to compat; Name() reports "groq@llama-3.3-70b"
agent, err = router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

An empty `BaseURL` defaults to `http://localhost:11434/v1` (Ollama).

## API Reference

### Interfaces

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

`Agent` is mandatory; every other interface is reached by type assertion.

The import path is `github.com/pardnchiu/go-llm-router/core`; the package it declares is `llmrouter`, so symbols read as `llmrouter.Agent`.

### router

| Symbol | Signature | Description |
|---|---|---|
| `router.Config` | `struct{ Name, APIKey string; Token any; BaseURL, AccountID, GatewayID string; EnableBinary bool; StateDir string }` | `Name` is `provider@model`; `Token` carries `*llmrouter.CopilotToken` / `*llmrouter.CodexToken` / `*llmrouter.GrokToken` for OAuth providers; `EnableBinary` and `StateDir` apply to `claude-code` and `agy` only |
| `router.New` | `func(config Config) (llmrouter.Agent, error)` | Builds the Agent for the prefix; an unknown prefix containing `@` becomes `compat[<prefix>]@<model>` |
| `router.NewDecision` | `func(config Config) (llmrouter.DecisionAgent, error)` | Builds a decision agent for `typesafe@` or `openrouter@`; any other prefix returns `[Invalid] router.NewDecision: ...` |

### Provider prefixes

| Prefix | Package | Credential | Streaming | Extras |
|---|---|---|---|---|
| `claude@` | `core/api_key/claude` | `APIKey` | ✓ | — |
| `openai@` | `core/api_key/openai` | `APIKey` | ✓ | Image, STT, TTS |
| `gemini@` | `core/api_key/gemini` | `APIKey` | ✓ | Image, STT, TTS, `ModelInfos`, `cachedContents` prefix cache |
| `xai@` | `core/grok` | `APIKey` | ✓ | Image |
| `deepseek@` | `core/api_key/deepseek` | `APIKey` | ✓ | `Usage` |
| `mistral@` | `core/api_key/mistral` | `APIKey` | ✓ | `ModelInfos` |
| `nvidia@` | `core/api_key/nvidia` | `APIKey` | ✓ | — |
| `ollama-cloud@` | `core/api_key/ollamacloud` | `APIKey` | ✓ | — |
| `openrouter@` | `core/api_key/openrouter` | `APIKey` | ✓ | Image, STT, TTS, Decisions, `Usage` |
| `cloudflare@` | `core/api_key/cloudflare` | `APIKey` + `AccountID` + `GatewayID` | ✓ | — |
| `compat@` / `compat[name]@` | `core/api_key/compat` | `APIKey` + `BaseURL` | ✓ | — |
| `copilot@` | `core/oauth/copilot` | `*llmrouter.CopilotToken` | ✓ | `Usage`, `ModelInfos` |
| `codex@` | `core/oauth/codex` | `*llmrouter.CodexToken` | ✓ | Image, `Usage` |
| `grok@` | `core/grok` | `*llmrouter.GrokToken` | ✓ | Image, `Usage` |
| `claude-code@` | `core/oauth/binary/claudecode` | Local `claude` CLI + `EnableBinary` | — | `Usage` |
| `agy@` | `core/oauth/binary/agy` | Local `agy` CLI + `EnableBinary` | — | `Usage` |
| `typesafe@` | `core/api_key/typesafe` | `APIKey` | — | Decisions only, built with `router.NewDecision` |

Every provider package exposes `New(llmrouter.Config) (*Agent, error)`. `grok.New` builds `grok@<model>` when `Token` holds a `*llmrouter.GrokToken` and `xai@<model>` from `APIKey` otherwise; with neither it returns `[Invalid] grok: New: APIKey or Token is required`. All but `compat` expose `Models(ctx, llmrouter.Config, llmrouter.ModelFilter) ([]string, error)`; `claude-code` takes no filter (`Models(ctx, llmrouter.Config)`) and returns the models the CLI resolves; `agy` takes no filter either and returns the base model names from `agy models`, mapping reasoning to the nearest effort the model publishes (`--effort`); `typesafe.Models(ctx, llmrouter.Config)` also takes no filter.

Prefix strings are exported as `llmrouter.PROVIDER_*` constants, and `llmrouter.Providers()` lists every built-in chat prefix grouped as CLI (`claude-code`, `agy`), OAuth (`codex`, `grok`, `copilot`), then API key (`claude`, `openai`, `gemini`, `xai`, `openrouter`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `cloudflare`); `compat` and `typesafe` are excluded.

### Reasoning levels

| Constant | String | Alias |
|---|---|---|
| `ReasoningNone` | `none` | — |
| `ReasoningLow` | `low` | `minimal` |
| `ReasoningMedium` | `medium` (`ReasoningDefault`) | — |
| `ReasoningHigh` | `high` | — |
| `ReasoningXHigh` | `xhigh` | `extra` |
| `ReasoningMax` | `max` | `ultra` |

| Function | Signature | Description |
|---|---|---|
| `ParseReasoning` | `func(s string) (Reasoning, bool)` | Returns `ReasoningDefault, false` when unparseable |
| `ClampReasoning` | `func(r, lo, hi Reasoning, provider, model string) Reasoning` | Emits a debug log whenever it clamps |
| `OpenAIEffortRange` | `func(model string) (low, high Reasoning)` | Effort range per OpenAI model generation |

`claude` ranges by model ID: `-4-5` / `-4-1` use a thinking budget up to `high` and send `none` as no thinking with `temperature` 0.3 (`TEMPERATURE_LOW`); `opus-5` starts at `low`, so `none` clamps to `low`; `sonnet-5` sends `none` as `thinking: {"type": "between_tools"}`; `fable` / `mythos` omit `thinking`; every other ID sends `thinking: {"type": "disabled"}`.

`gemini` ranges by model ID: `gemini-3` / `gemini-4` / `-latest` use `thinkingLevel` from `low` to `high`; `gemini-2.5-*` uses a thinking budget from `none` to `high`. `deepseek` spans `none` to `max` and sends the level as `reasoning_effort`.

### Modes

| Symbol | Signature | Description |
|---|---|---|
| `ModeDefault` / `ModeFast` | `Mode` | `fast` maps onto each vendor's priority tier |
| `ParseMode` | `func(s string) (Mode, bool)` | Accepts `default` / `fast` |
| `SupportFast` | `func(providerName, model string) bool` | Decides whether a model generation offers a fast tier |
| `WarnFastDowngrade` | `func(providerName, model, tier string)` | Warns when the served tier is neither `fast` nor `priority` |

### Model filters

| Symbol | Signature | Description |
|---|---|---|
| `ModelFilter` | `struct{ TextOnly, STTOnly, TTSOnly, ImageOnly, DecisionOnly bool }` | Multiple flags intersect; `DecisionOnly` is honored by `openrouter` only |
| `IsTextModel` / `IsSTTModel` / `IsTTSModel` / `IsImageModel` | `func(id string) bool` | Marker-based classification; `IsImageModel` excludes video models |
| `MatchModelFilter` | `func(id string, filter ModelFilter) bool` | Used by the `openai`, `gemini`, `xai`, and `grok` listings; ignores `DecisionOnly` |
| `ModelInfo` | `struct{ ID string; Thinking bool; Efforts, Endpoints []string }` | Element type returned by `ModelInfos` |

Flag support differs per provider; an unsupported flag is ignored rather than rejected:

| Provider | `TextOnly` | `STTOnly` | `TTSOnly` | `ImageOnly` | Source |
|---|---|---|---|---|---|
| `openai`, `gemini`, `xai`, `grok` | ✓ | ✓ | ✓ | ✓ | model-ID markers |
| `openrouter` | ✓ | ✓ | ✓ | ✓ | `/api/v1/images/models`, `/api/v1/models?output_modalities=speech` / `transcription` / `decisions` (`DecisionOnly`) |
| `cloudflare` | ✓ | ✓ | ✓ | — | Workers AI task name |
| `claude`, `copilot`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `codex` | ✓ | — | — | — | model-ID markers |

### Messages and output

| Type | Description |
|---|---|
| `Message` | `Role` / `Content` (`string` or `[]ContentPart`) / `ReasoningContent` / `ToolCalls` / `ToolCallID` |
| `ContentPart`, `ImageURL` | `text` and `image_url` parts; `image_url` accepts a data URI |
| `Tool`, `ToolFunction` | OpenAI-shaped tool definitions with `Parameters` as `json.RawMessage` |
| `ToolCall` | Carries Gemini's `ThoughtSignature` |
| `Output`, `OutputChoices` | `Choices` / `Usage` / `ServiceTier` / `Error` |
| `Usage` | `Input` / `Output` / `CacheCreate` / `CacheRead`, with a custom `UnmarshalJSON` that absorbs each vendor's field names |

`Usage.UnmarshalJSON` adds `prompt_tokens` to `input_tokens` and `completion_tokens` to `output_tokens`, then subtracts `prompt_tokens_details.cached_tokens` from `Input` and folds it into `CacheRead` so cache hits are not billed twice. Gemini counts `thoughtsTokenCount` toward `Output`.

### Streaming

| Symbol | Description |
|---|---|
| `StreamEvent` | `Type` is `text` / `reasoning` / `tool_call` / `usage` / `done` / `error` |
| `ToolCallDelta` | Streamed tool-call increment with `Index` and `ThoughtSignature` |
| `StreamError` | Carries `Provider` / `Code` / `Body`; `errors.As` recovers the upstream status |
| `ErrStreamUnsupported` | Wrapped in `StreamError.Err` when the upstream answers with non-SSE content |
| `OpenStream` | `func(ctx, client, url, headers, body, label) (*http.Response, error)` |
| `StreamChat` / `StreamResponses` | Parse Chat Completions and Responses API SSE into an event channel |
| `ScanSSE` | `func(reader *bufio.Reader, handle func(event, data string) bool) error`; returns `[Limit]` when one frame exceeds `StreamBodyLimit` |
| `WatchIdle` | `func(body io.ReadCloser, label string) io.ReadCloser`; wraps an SSE body with the idle and repetition watchdog (`OpenStream` applies it) |
| `SetIdleWindow` | `func(body io.Reader, probe time.Duration)`; replaces the first-probe delay of a watched body; Gemini sets `TimeoutWait` |
| `TouchIdle` | `func(body io.Reader, deltas ...string)`; parsers mark a frame as content and feed its text to repetition detection |
| `DecodeFrame` | `func(body io.Reader, label, data string, v any) (bool, error)`; skips an undecodable frame, errors on the third in a row (or the first on an unwatched body) |
| `StreamProbeInterval` / `StreamRecheckInterval` / `StreamMaxProbeFailures` | 30 s / 10 s / 3 |
| `StreamRepeatWindow` / `StreamRepeatMaxPeriod` / `StreamRepeatMaxBytes` / `StreamRepeatCheckBytes` | 16 KiB window, 4 KiB longest repeated segment, 4 distinct bytes, checked every 512 bytes |
| `StreamBodyLimit` / `ErrorBodyLimit` / `ErrorFrameLimit` / `JSONBodyLimit` | Read caps of 64 MiB / 8 KiB / 512 B / 64 KiB; `StreamBodyLimit` bounds a single SSE frame (not the whole stream) and OpenAI speech downloads |

### Images

```go
type ImageOptions struct {
	AspectRatio string // "1:1" "16:9" "4:3"
	Size        string // "1k" "2k" "4k"
	Quality     string // "low" "medium" "high"
	RefImageB64 string
	RefMime     string
}

type ImageResult struct {
	B64      string
	MimeType string
	Revised  string
}
```

| Provider | Image model | Endpoint | Result |
|---|---|---|---|
| `openai` | agent model, e.g. `openai@gpt-image-2` | `/v1/images/generations`, `/v1/images/edits` with a reference | PNG (`output_format`), `Revised` set |
| `codex` | backend default | ChatGPT Codex Responses, `image_generation` tool | PNG, `Revised` set |
| `gemini` | agent model, e.g. `gemini@gemini-3.1-flash-image` | `:generateContent` | JPEG |
| `xai` / `grok` | agent model, e.g. `xai@grok-imagine-image-2.0` | `/v1/images/generations` and `/v1/images/edits` | JPEG |
| `openrouter` | agent model, e.g. `openrouter@google/gemini-2.5-flash-image` | `/api/v1/images` | `media_type` from the response |

| Option | `openai` | `codex` | `gemini` | `xai` / `grok` | `openrouter` |
|---|---|---|---|---|---|
| `AspectRatio` + `Size` | `size` as `WIDTHxHEIGHT` | ignored by the endpoint | `imageConfig.aspectRatio` / `.imageSize` | `aspect_ratio` / `resolution`, `4k` clamped to `2k` | `aspect_ratio` / `resolution` |
| `Quality` | `quality` | ignored by the endpoint | no counterpart | `quality` | `quality` |
| `RefImageB64` | `image` file field on `/v1/images/edits` | `input_image` part | `inline_data` part | `image.url` on `/v1/images/edits` | `input_references` data URL |

`ImagePixelSize` applies `Size` to the **short** edge: `16:9` + `1k` becomes `1824x1024`. Scaling the long edge instead falls below the endpoint's minimum pixel budget and is rejected. The ChatGPT Codex backend always answers `1254x1254` at `quality: low`, so `codex` forwards neither option.

### Audio

```go
type STTOptions struct{ Prompt, Language, MimeType string }
type TTSOptions struct{ Voice, Format string } // wav (default) / mp3 / opus / aac / flac / pcm
```

| Provider | STT | TTS | Notes |
|---|---|---|---|
| `openai` | `/v1/audio/transcriptions` | `/v1/audio/speech` | Model is the agent model; default voice `alloy`; audio over 64 MiB returns `[Limit]` |
| `openrouter` | multipart `/api/v1/audio/transcriptions` | `/api/v1/audio/speech` | An empty `Voice` resolves to the first `supported_voices` entry of the model in the OpenRouter catalog; a voice outside that list fails locally with the valid list; only `mp3` passes through, every other `Format` requests `pcm` and returns WAV via `WrapPCM16`; audio over 256 MiB returns `[Limit]`, so use `mp3` or split long text |
| `gemini` | verbatim transcript via `:generateContent` | `AUDIO` modality of `:generateContent` | Default voice `Kore`; PCM is wrapped into WAV by `WrapPCM16` |

| Function | Signature | Description |
|---|---|---|
| `PCMRate` | `func(mime string) int` | Reads the rate from `audio/L16;rate=24000`, falling back to `24000` |
| `WrapPCM16` | `func(pcm []byte, rate int) ([]byte, error)` | Prepends a 44-byte WAV header; returns `[Invalid]` for a non-positive or oversized rate and `[Limit]` when the PCM exceeds the WAV size field |
| `DataURI` | `func(mime, b64 string) string` | Defaults to `image/png` when mime is empty |

### Decisions

```go
type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}

type DecisionQuestion struct {
	Type         DecisionType // DecisionNoul / DecisionChoice / DecisionScore
	Instructions any
	Criteria     any
}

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

| `Type` | `Criteria` | Answer |
|---|---|---|
| `DecisionNoul` | optional `{"true": ..., "false": ...}` | `Noul` in 0–1 |
| `DecisionChoice` | required map of option → description | `Choice`, `Confidence`, `Probabilities` per option |
| `DecisionScore` | required ordered slice of levels | `Score` (probability-weighted index), `Confidence`, `Legend`, `Probabilities` per level |

| Provider | Package | Endpoint | `Models` |
|---|---|---|---|
| `typesafe@` | `core/api_key/typesafe` | `POST https://api.typesafe.ai/v1/systemone` | `typesafe.Models(ctx, llmrouter.Config)`, no filter |
| `openrouter@` | `core/api_key/openrouter` | `POST https://openrouter.ai/api/alpha/decisions` | `openrouter.Models` with `ModelFilter{DecisionOnly: true}` |

| Symbol | Signature | Description |
|---|---|---|
| `DecisionBody` | `func(model string, state any, questions map[string]DecisionQuestion) (map[string]any, error)` | Shared request builder; returns `[Invalid] decision...` for an empty model, nil `state`, empty `questions`, or an unknown `Type` before any network call |
| `DecisionResponse` / `(DecisionResponse).Result` | `struct` / `func(label string) (*DecisionResult, error)` | Shared wire decoder; an empty `answers` returns `[Upstream] <label>: response has no answers` |
| `typesafe.New` | `func(config llmrouter.Config) (*Agent, error)` | Decision-only agent with `Name` and `Decide`; an empty `APIKey` returns `[Denied]` |

`Usage.CacheRead` is filled from OpenRouter's `input_tokens_details.cached_tokens`; TypeSafe reports no cache tokens.

### OAuth

`core/oauth/login/copilot`, `core/oauth/login/codex`, and `core/oauth/login/grok` (packages `copilot` / `codex` / `grok`, imported as `oauthlogincopilot` / `oauthlogincodex` / `oauthlogingrok` to avoid clashing with the provider packages) expose the same shape:

| Function | Signature | Description |
|---|---|---|
| `Load` | `func() (*llmrouter.XxxToken, error)` | Reads and decodes the token from the keychain |
| `HasToken` | `func() bool` | Reports whether a login exists |
| `ClearToken` | `func() error` | Removes the token, legacy key included |
| `LoginWithCallback` | `func(ctx, onCode/onURL) (*llmrouter.XxxToken, error)` | Device flow for Copilot (yields `*DeviceCode`), PKCE authorization URL for Codex and Grok; the Codex and Grok callbacks ignore requests whose `state` does not match |
| `Login` | `func(ctx, onURL, onCode) (*llmrouter.CodexToken, error)` | Codex only: runs the browser callback and device code logins at once and returns the first token |
| `LoginWithDeviceCode` | `func(ctx, onCode func(*DeviceCode)) (*llmrouter.CodexToken, error)` | Codex only: device code login without a local browser, polling up to `TimeoutWait` |
| `Submit` | `func(input string) error` | Grok only: completes a pending `LoginWithCallback` with a pasted authorization code or full callback URL |
| `EnsureFresh` / `EnsureFreshSession` | `func(ctx, token[, refresh]) (...)` | Refreshes `ExpirySafety` (60 seconds) before expiry; Copilot additionally exchanges a short-lived session token; Codex and Grok reject a token response that is not HTTP 200 or has no access token, at login and refresh alike |

### Usage queries

```go
type UsageRemaining struct {
	FiveHour *float64 // percentage left in the 5-hour window
	Week     *float64 // percentage left in the weekly window
	Balance  *float64 // account balance or credits left
	Total    *float64 // percentage left of the overall quota
}
```

Every package exposes `Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error)`:

| Package | Credentials | Fields set |
|---|---|---|
| `core/api_key/openrouter` | `APIKey` | `Balance` (`total_credits - total_usage`) |
| `core/api_key/deepseek` | `APIKey` | `Balance` |
| `core/oauth/copilot` | `Token` | `Total` (chat or premium interactions) |
| `core/oauth/codex` | `APIKey`, optional `AccountID` | `FiveHour`, `Week` |
| `core/grok` | `APIKey` (OAuth access token only) | `Total` (credits) |
| `core/oauth/binary/claudecode` | None (runs `claude -p /usage`) | `FiveHour`, `Week` |
| `core/oauth/binary/agy` | `Model` (runs `agy -p /usage`; `gemini*` models read the `Gemini Models` quota group, others `Claude and GPT models`) | `FiveHour`, `Week` |

### Miscellaneous

| Symbol | Signature | Description |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong` (15-minute) timeout |
| `NewStreamHTTPClient` | `func() *http.Client` | Adds a `TimeoutHTTPShort` (15-second) response-header timeout; used by `codex`, `xai` / `grok`, and the Codex / Grok OAuth requests |
| `App` / `SetApp` / `CurrentApp` | `struct{Name, URL}` / `func(name, url string)` / `func() App` | Process-wide atomic app identity used for `User-Agent` and OpenRouter `HTTP-Referer` / `X-Title` headers; defaults to `DEFAULT_APP_NAME` (`pardnchiu/go-llm-router`) and `DEFAULT_APP_URL` |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | Clones the client with a transport that sets `User-Agent` to `CurrentApp().Name` when unset; used by API-key providers and Grok API-key clients |
| `TimeoutHTTPShort` / `TimeoutHTTPLong` / `TimeoutWait` | `time.Duration` | 15 s listing, usage, and header timeout / 15 min request timeout / 10 min device code wait and Gemini idle window |
| `IntervalBackoff` / `ExpiryToken` / `ExpirySafety` | `time.Duration` | 5 s device code poll step / 1 h default token lifetime and Gemini cache TTL / 60 s refresh margin |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude, the `gpt-5` family, `deepseek-reasoner`, and Gemini previews reject `temperature` |
| `ResponsesAPI` | `func(providerName, model string) bool` | Chooses Responses over Chat Completions for OpenAI and Copilot |
| `Temperature` / `WithTemperature` / `ApplyTemperature` | `int` / `func(ctx, t Temperature) context.Context` / `func(ctx, body map[string]any)` | `TemperatureNone` / `Low` / `Medium` / `High`; providers call `ApplyTemperature` on request bodies that already carry `temperature` |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3 (default) / 0.7 / 0.9 |
| `WithPreloadTools` / `PreloadTools` | `func(ctx, names []string) context.Context` / `func(ctx) []string` | Tool names whose schemas `claude-code` and `agy` inline up front; an empty list leaves `ctx` unchanged |
| `StripReasoning` | `func(messages []Message) []Message` | Copies the slice with `ReasoningContent` cleared; OpenAI-compatible providers and `copilot` apply it before sending |
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | Attaches a session ID for prompt caching; blank IDs are ignored |
| `SessionID` / `SessionUUID` | `func(ctx context.Context) string` | Raw ID, or its SHA-256-derived UUID; empty when unset |
| `WithCacheTTL` / `CacheTTL` | `func(ctx, ttl string) context.Context` / `func(ctx) string` | Requests a prompt-cache TTL; only `claude-code` reads it (`"1h"`, otherwise 5 minutes) |
| `PROVIDER_*` / `Providers` | `const string` / `func() []string` | Built-in provider prefixes |
| `claudecode.CheckBinary` / `claudecode.Is` | `func() error` / `func(name string) bool` | Checks the `claude` CLI is on `PATH`; reports whether a name uses the `claude-code` prefix |
| `agy.CheckBinary` / `agy.Is` | `func() error` / `func(name string) bool` | Checks the `agy` CLI is on `PATH`; reports whether a name uses the `agy` prefix |
| `texttool.ErrEmptyReply` | `error` | `[Upstream] reply: neither an answer nor tool calls`; returned (wrapped as `claude: ...` / `agy: ...`) when a CLI reply holds neither text nor tool calls |
| `texttool.SessionDir` | `func(ctx context.Context) string` | Folder name for the session state of a CLI provider: the raw session ID, or `SessionUUID` when the ID is not a single safe path element |
| `HTTPErrorLabel` | `func(code int, err error) string` | Error label for an HTTP failure: `Canceled` / `Timeout` from the context error, `Unavailable` with no response, then by status (`Invalid`, `Denied`, `Limit`, `Not found`, `Conflict`, `Timeout`, `Unavailable`), `Upstream` otherwise |
| `TruncateFrame` | `func(data string) string` | Caps an SSE frame in error messages at 512 bytes |
| `summary.VoiceReply` | `func(ctx, text string) (string, error)` | Compresses text over 320 characters into a speakable reply via Gemini, using `GEMINI_API_KEY` from the keychain |

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
