# go-llm-router - Architecture

Last updated: 2026-12-25

> Back to [README](../README.md)

## Table of Contents

- [Overview](#overview)
- [Module: core](#module-core)
- [Module: router](#module-router)
- [Module: provider adapters](#module-provider-adapters)
- [Module: streaming](#module-streaming)
- [Module: oauth](#module-oauth)
- [Module: multimodal](#module-multimodal)
- [Module: decisions](#module-decisions)
- [Module: model listing and filters](#module-model-listing-and-filters)
- [Data Flow](#data-flow)
- [State Machines](#state-machines)

## Overview

```mermaid
graph TB
    App[Caller] --> Router[router.New]
    App --> DecisionRouter[router.NewDecision]
    DecisionRouter --> DecisionAgents[typesafe / openrouter decision agents]
    DecisionAgents --> Core
    Router --> Registry[newFn prefix table]
    Registry --> KeyAgents[Key-based agents]
    Registry --> OAuthAgents[OAuth agents]
    Registry --> CompatAgent[compat agent]
    Registry --> CLIAgent[claude-code / agy agents]

    KeyAgents --> Core[core contracts]
    OAuthAgents --> Core
    CompatAgent --> Core
    CLIAgent --> Core
    CLIAgent --> TextTool[core/oauth/binary/texttool]
    CLIAgent --> LocalCLI[local claude / agy CLI]

    OAuthAgents --> OAuth[core/oauth/login]
    OAuth --> Keychain[go-pkg keychain]

    Core --> Stream[Stream event normalization]
    Core --> Usage[Usage normalization]
    Core --> Media[Image / audio interfaces]
    Core --> Decision[Decision interface]
    Core --> HTTP[go-pkg http]
```

`core` defines contracts and shared behavior and knows no concrete provider; provider packages depend on `core` one-way. Provider packages are grouped by how they authenticate: `core/api_key/*` (API key), `core/oauth/{codex,copilot}` (OAuth tokens, with the login and refresh flows in `core/oauth/login/*`), and `core/oauth/binary/*` (local CLI binaries). `core/grok` serves both an API key (`xai`) and an OAuth token (`grok`) against the same xAI API, so it sits on its own. Shared wire logic lives in two helper packages: `core/oauth/copilot/response` (Responses input/tool conversion, used by `copilot`, `openai`, `codex`, and `grok`) and `core/oauth/binary/texttool` (the text `<tool_call>` protocol, its prompts, and transcript rendering, used by `claudecode` and `agy`). Only one direct provider-to-provider import exists: `codex` reuses the `openai` image helpers.

## Module: core

Holds the Agent contract, message and usage types, and the reasoning / mode / streaming / model-classification logic every provider shares.

```mermaid
graph TB
    subgraph core
        Type[type.go<br/>Agent / Message / Output / Usage]
        Reasoning[reasoning.go<br/>Reasoning / ModelFilter]
        Mode[mode.go<br/>Mode / SupportFast]
        Provider[provider.go<br/>SupportTemperature / ResponsesAPI]
        Stream[stream.go<br/>OpenStream / StreamChat / StreamResponses]
        SSE[sse.go<br/>ScanSSE]
        Idle[idle.go<br/>WatchIdle / TouchIdle / DecodeFrame]
        Prefix[prefix.go<br/>PROVIDER_* / Providers]
        Image[image.go<br/>ImageAgent / ImagePixelSize]
        Audio[audio.go<br/>STTAgent / TTSAgent / WrapPCM16]
        DecisionFile[decision.go<br/>DecisionAgent / DecisionBody / HTTPErrorLabel]
        Session[session.go<br/>WithSessionID / SessionUUID]
        Temp[temperature.go<br/>WithTemperature / ApplyTemperature]
        Preload[preload_tools.go<br/>WithPreloadTools / PreloadTools]
        AppID[app.go<br/>SetApp / CurrentApp / WithUserAgent]
    end
    Stream --> SSE
    Stream --> Idle
    Image --> Type
    Audio --> Type
    DecisionFile --> Type
    Reasoning --> Type
```

| File | Responsibility |
|---|---|
| `type.go` | `Agent` / `StreamAgent` interfaces, message and tool types, cross-provider field absorption in `Usage.UnmarshalJSON` |
| `reasoning.go` | Six reasoning levels, alias parsing, `ClampReasoning`, marker-based model classification and `ModelFilter` |
| `mode.go` | `default` / `fast` modes and per-vendor fast-tier support |
| `provider.go` | `temperature` support, Responses API routing, the shared HTTP client |
| `stream.go` / `sse.go` | SSE scanning, event normalization for both stream formats, error wrapping |
| `idle.go` | Stream watchdog: idle and contentless probes, degenerate-repetition detection, tolerance for isolated undecodable frames |
| `prefix.go` | `PROVIDER_*` prefix constants and `Providers()` |
| `image.go` / `audio.go` | Optional multimodal interfaces plus pure helpers for sizing, sample rate, and WAV framing |
| `decision.go` | `DecisionAgent`, question and answer types, the shared request builder and response decoder, and the HTTP error labeler |
| `session.go` | Context-scoped session ID, hashed into a UUID that providers send as a prompt-cache key or affinity header, plus a requested cache TTL; CLI providers use the raw ID as the state folder name when it is a single safe path element, and the UUID otherwise |
| `temperature.go` | Context-scoped temperature override and the `TEMPERATURE_*` presets |
| `preload_tools.go` | Context-scoped list of tool names whose schemas CLI providers inline |
| `app.go` | Process-wide atomic app identity (`SetApp` / `CurrentApp`) and `WithUserAgent` HTTP transport wrapper used by API-key and Grok clients |

## Module: router

The single assembly point: it turns a `provider@model` string into a concrete Agent.

```mermaid
graph TB
    Name["Name: provider@model"] --> Cut[Split prefix and model]
    Cut --> Lookup{Prefix in newFn?}
    Lookup -- yes --> Build[Call its constructor]
    Lookup -- "no, but has @" --> Rewrite["Rewrite to compat[prefix]@model"]
    Lookup -- "no, no @" --> Err[unknown provider error]
    Rewrite --> Build
    Build --> Agent[llmrouter.Agent]
```

Prefixes also carry a bracketed instance name (`compat[lmstudio]@model`); `compatPrefix` extracts it and it becomes the Agent's `Name()` prefix, so one compat adapter can represent several endpoints at once.

`router.NewDecision` is a second, smaller factory for decision agents: it accepts only `typesafe@` and `openrouter@` and returns `llmrouter.DecisionAgent`.

## Module: provider adapters

Every provider package uses the same file layout; only the conversion logic differs.

```mermaid
graph TB
    subgraph provider
        New[new.go<br/>Agent struct / Name]
        Send[send.go<br/>Message conversion / non-stream request]
        StreamFile[stream.go<br/>Streaming request]
        Models[models.go<br/>Model listing + filter]
        ReasoningFile[reasoning.go<br/>ReasoningLimits]
        Extra[usage.go / image.go / audio.go<br/>Optional capabilities]
    end
    New --> Send
    New --> StreamFile
    Send --> CoreHTTP[core / go-pkg http]
    StreamFile --> CoreStream[llmrouter.OpenStream]
    Models --> Filter[ModelFilter]
```

| Group | Packages | Wire format |
|---|---|---|
| OpenAI-compatible | `openai`, `deepseek`, `mistral`, `nvidia`, `openrouter`, `ollamacloud`, `cloudflare`, `compat` | Chat Completions; newer OpenAI generations switch to Responses, sending system prompts as a leading `developer` input item |
| Anthropic | `claude` | Messages API with thinking-budget conversion |
| Google | `gemini` | `:generateContent` with raw JSON Schema tools (`parametersJsonSchema`) and `cachedContents` |
| xAI | `grok` (`xai@` with an API key, `grok@` with an OAuth token) | Responses API with one body builder and SSE parser for both prefixes (the server-side `x_search` tool is added when function tools are present), plus the image endpoints; the prefixes differ only in the `Authorization` header |
| TypeSafe | `typesafe` | Decision-only `/v1/systemone`; no chat path |
| OAuth proxies | `copilot`, `codex` | Vendor-internal Responses endpoints requiring a session token |
| Claude Code CLI | `claudecode` | No HTTP: drives a local `claude -p` process over stream-json, renders tools through the shared `texttool` `<tool_call>` protocol, and keeps one process per session (idle ones reaped after 15 minutes) |
| Antigravity CLI | `agy` | No HTTP: drives a local `agy` stream-json process through a dedicated custom agent that exposes only native `search_web`, renders tools through the shared `texttool` protocol, sends text only (images are replaced by a placeholder), and keeps one process per session (idle ones reaped after 15 minutes); with `StateDir` it resumes via `--conversation`, otherwise the conversation and its `brain/` transcript are deleted when the process closes |

`agy` deliberately uses the CLI's headless stream-json mode instead of the Agent Client Protocol (`agy acp`). Both CLI providers stay on the same packaging as `claudecode` — one stream-json process per session, the shared `texttool` protocol, and `Send` only — so the two can be developed and maintained as one pattern; Claude Code has no native ACP. ACP's main extra is streaming thought text (`agent_thought_chunk`), which brings nothing while the CLI providers expose no `SendStream`; switching `agy` to ACP is worth revisiting only when that changes.

## Module: streaming

Both upstream formats collapse onto one event type, so callers never tell them apart.

```mermaid
graph LR
    Req[OpenStream] --> Check{Content-Type}
    Check -- text/event-stream --> Scan[ScanSSE]
    Check -- anything else --> Unsupported[StreamError + ErrStreamUnsupported]
    Scan --> Chat[StreamChat<br/>Chat Completions]
    Scan --> Responses[StreamResponses<br/>Responses API]
    Chat --> Events[StreamEvent channel]
    Responses --> Events
    Events --> Text[text]
    Events --> Reason[reasoning]
    Events --> Tool[tool_call]
    Events --> UsageEvt[usage]
    Events --> Done[done / error]
```

`OpenStream` wraps every SSE body in `WatchIdle`; the `Send` paths that parse SSE themselves (`codex`, `xai`, `grok`) wrap theirs too. Three consecutive probes without data or without content, or degenerate repetition in the latest output, end the stream with a `[Timeout]` error wrapping `context.DeadlineExceeded`, so callers can retry it like any timeout. Isolated undecodable frames are skipped and only three in a row fail the stream. Streams are not length-capped, but a single frame over 64 MiB ends the stream with a `[Limit]` error; frames quoted in errors are cut at 512 bytes and error bodies at 8 KiB.

## Module: oauth

All three OAuth login flows (`core/oauth/login/{copilot,codex,grok}`) share one skeleton and store tokens in the keychain.

```mermaid
graph TB
    subgraph oauth
        Login[LoginWithCallback / Login<br/>device flow / PKCE / device code]
        Submit[Submit<br/>pasted code, Grok]
        Store[Load / HasToken / ClearToken]
        Fresh[EnsureFresh / EnsureFreshSession]
    end
    Submit --> Login
    Login --> Keychain[(keychain)]
    Store --> Keychain
    Fresh --> Keychain
    Fresh --> Agent[Agent.authHeader]
    Agent --> Upstream[Provider endpoint]
```

`Load` reads the current key first and falls back to the legacy `agenvoy.*` key; Copilot adds one more exchange for a short-lived session token. The Codex and Grok callback servers check `state` before anything else and ignore requests that do not match, so an unrelated request cannot end a login; repeated callbacks never block it. A token response that is not HTTP 200 or has no access token is rejected with an error.

## Module: multimodal

```mermaid
graph TB
    ImageAgent[llmrouter.ImageAgent] --> OpenAIImg[openai<br/>/v1/images/*]
    ImageAgent --> CodexImg[codex<br/>Responses image_generation]
    ImageAgent --> GeminiImg[gemini<br/>:generateContent]
    ImageAgent --> GrokImg[xai / grok<br/>/v1/images/*]
    ImageAgent --> OpenRouterImg[openrouter<br/>/api/v1/images]
    STT[llmrouter.STTAgent] --> OpenAISTT[openai<br/>/v1/audio/transcriptions]
    STT --> GeminiSTT[gemini<br/>verbatim transcript]
    STT --> OpenRouterSTT[openrouter<br/>/api/v1/audio/transcriptions]
    TTS[llmrouter.TTSAgent] --> OpenAITTS[openai<br/>/v1/audio/speech]
    TTS --> GeminiTTS[gemini<br/>AUDIO modality + WrapPCM16]
    TTS --> OpenRouterTTS[openrouter<br/>/api/v1/audio/speech + WrapPCM16]
```

Image and audio models are the agent model; `codex` alone generates from its chat model on the backend. Speech downloads are capped at 64 MiB for `openai` and 256 MiB for `openrouter`, whose models accept much longer text; larger audio returns a `[Limit]` error instead of being cut.

## Module: decisions

```mermaid
graph TB
    NewDecision[router.NewDecision] --> TypeSafeAgent[typesafe.Agent<br/>decision-only]
    NewDecision --> OpenRouterAgent[openrouter.Agent]
    NewRouter[router.New] --> OpenRouterAgent
    TypeSafeAgent --> Body[llmrouter.DecisionBody]
    OpenRouterAgent --> Body
    Body --> TypeSafeAPI[typesafe<br/>/v1/systemone]
    Body --> OpenRouterAPI[openrouter<br/>/api/alpha/decisions]
    TypeSafeAPI --> Decode[DecisionResponse.Result]
    OpenRouterAPI --> Decode
    Decode --> Result[llmrouter.DecisionResult]
```

Both upstreams speak the same request and response shape, so the adapters share one builder and one decoder in `core/decision.go` and differ only in endpoint and headers. `core/api_key/typesafe` implements `DecisionAgent` without `Send`, which is why it has its own factory instead of a `router.New` prefix. Upstream failures are labeled by `HTTPErrorLabel`; request validation happens in `DecisionBody` before any network call.

## Module: model listing and filters

```mermaid
graph LR
    Models[provider.Models] --> Markers[Model-ID markers<br/>llmrouter.MatchModelFilter]
    Models --> Catalog[Vendor catalogs]
    Models --> TextOnlyOnly[TextOnly only<br/>llmrouter.IsTextModel]
    Markers --> MarkerProviders[openai / gemini / xai / grok<br/>all four flags; ImageOnly excludes video]
    Catalog --> OpenRouterCat[openrouter<br/>/images/models, ?output_modalities=speech / transcription / decisions]
    Catalog --> CloudflareCat[cloudflare<br/>Workers AI task name]
    TextOnlyOnly --> TextProviders[claude / copilot / deepseek / mistral / nvidia / ollama-cloud / codex]
    Models --> Infos[ModelInfos<br/>thinking / efforts / endpoints]
```

Three strategies coexist. `openai`, `gemini`, `xai`, and `grok` classify model IDs with `MatchModelFilter`, honoring all four flags. `openrouter` reads its own catalogs: `ImageOnly` from `/api/v1/images/models` (the exact catalog `/api/v1/images` accepts), `TTSOnly` / `STTOnly` / `DecisionOnly` from `/api/v1/models?output_modalities=speech` / `transcription` / `decisions`. `cloudflare` filters on the Workers AI task name (`Text Generation` / `Automatic Speech Recognition` / `Text-to-Speech`) and ignores `ImageOnly`. Every other provider honors only `TextOnly`; `typesafe.Models` takes no filter and lists only decision models.

## Data Flow

```mermaid
sequenceDiagram
    participant Caller
    participant Router as router.New
    participant Agent as provider.Agent
    participant Core as core
    participant API as Provider endpoint

    Caller->>Router: Config{Name, APIKey/Token}
    Router-->>Caller: llmrouter.Agent
    Caller->>Agent: Send / SendStream
    Agent->>Core: ClampReasoning / SupportFast / SupportTemperature / ApplyTemperature
    Agent->>Agent: Convert messages and tools
    Agent->>API: HTTP request
    alt Streaming
        API-->>Agent: SSE frames
        Agent->>Core: StreamChat / StreamResponses
        Core-->>Caller: StreamEvent channel
    else Non-streaming
        API-->>Agent: JSON
        Agent->>Core: Usage.UnmarshalJSON
        Agent-->>Caller: Output + status code
    end
```

## State Machines

OAuth token lifecycle:

```mermaid
stateDiagram-v2
    [*] --> LoggedOut
    LoggedOut --> LoggedIn: LoginWithCallback
    LoggedIn --> Valid: EnsureFresh (not expired)
    LoggedIn --> Refreshing: less than 60s to expiry
    Refreshing --> Valid: refresh succeeded
    Refreshing --> LoggedOut: refresh failed
    Valid --> LoggedIn: next request
    LoggedIn --> LoggedOut: ClearToken
```

Stream event lifecycle:

```mermaid
stateDiagram-v2
    [*] --> Connecting
    Connecting --> Streaming: Content-Type is text/event-stream
    Connecting --> Failed: non-SSE or upstream error
    Streaming --> Streaming: text / reasoning / tool_call / usage
    Streaming --> Completed: done
    Streaming --> Failed: error frame
    Streaming --> Failed: idle / repetition timeout or 3 bad frames
    Completed --> [*]
    Failed --> [*]
```

***

©️ 2026 [邱敬幃 Pardn Chiu](https://www.linkedin.com/in/pardnchiu)
