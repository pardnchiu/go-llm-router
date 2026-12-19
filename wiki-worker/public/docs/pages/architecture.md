# Architecture

`go-llm-router` has three layers: the contract layer (`core`), the assembly layer (`core/router`), and the provider adapters. This page shows only the layer relationships; per-module diagrams, sequence diagrams, and state machines live in the [full architecture document](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.md).

## Overview

```mermaid
graph TB
    App[Caller] --> Router[router.New]
    Router --> Registry[newFn prefix table]
    Registry --> KeyAgents[API-key agents core/api_key]
    Registry --> GrokAgent[xai / grok agent core/grok]
    Registry --> OAuthAgents[OAuth agents core/oauth]
    Registry --> CompatAgent[compat agent]
    Registry --> CLIAgents[claude-code / agy agents core/oauth/binary]
    KeyAgents --> Core[core contracts]
    GrokAgent --> Core
    OAuthAgents --> Core
    CompatAgent --> Core
    CLIAgents --> Core
    CLIAgents --> TextTool[texttool protocol]
    CLIAgents --> CLI[claude / agy CLI process]
    OAuthAgents --> Login[core/oauth/login]
    GrokAgent --> Login
    Login --> Keychain[go-pkg keychain]
    Core --> Stream[Stream event normalization]
    Core --> Usage[Usage normalization]
    Core --> Media[Image / audio interfaces]
```

## Layers

| Layer | Packages | Responsibility | Dependency direction |
|---|---|---|---|
| Contract | `core` | Agent interfaces, message and usage types, reasoning levels, modes, model classification, SSE normalization, optional multimodal interfaces | depends on no provider |
| Assembly | `core/router` | Builds an Agent from `provider@model`; rewrites unknown prefixes to compat | depends on `core` and every provider |
| Adapters | API key: `core/api_key/{claude,openai,gemini,deepseek,mistral,nvidia,ollamacloud,openrouter,cloudflare,compat,typesafe}`; both auth methods: `core/grok`; OAuth: `core/oauth/codex`, `core/oauth/copilot`; local CLI: `core/oauth/binary/claudecode`, `core/oauth/binary/agy` | Message conversion, wire-format differences, model listings, optional capabilities | depend on `core` and the shared helpers |
| Shared helpers | `core/oauth/copilot/response`, `core/oauth/binary/texttool` | Responses API input/tool/output conversion; the text tool-call protocol for CLI providers (prompts, reply parsing, transcript rendering) | depend on `core` |
| Credentials | `core/oauth/login/copilot`, `core/oauth/login/codex`, `core/oauth/login/grok` | Login flows, token storage and refresh | depend on `core` and the go-pkg keychain |
| Utility | `core/api_key/gemini/summary` | `VoiceReply`: rewrites text over 320 characters into a spoken summary via Gemini, key read from the keychain `GEMINI_API_KEY` | depends on go-pkg only |

Among other tools that call many LLM APIs, LiteLLM, Bifrost, and GoModel are positioned as AI gateways deployed as a separate service, while `go-llm-router` is a library imported into your Go program with no proxy in between. OpenRouter is a hosted unified interface; here each provider is called directly with its own API key or OAuth token, and `openrouter` is itself one of the 16 provider prefixes. LangChainGo, Eino, and Genkit are application frameworks for chains, agents, and RAG; this project covers only the provider call layer and is used on its own. go-openai and openai-go focus on the OpenAI API, whereas one `Agent` interface here switches across 16 provider prefixes. Alongside gollm, GoAI, Jetify AI, and the Python library any-llm, which also wrap multiple providers, `go-llm-router` brings `provider@model` string routing, drivers for the local Claude Code and Antigravity CLIs, Copilot / Codex / Grok OAuth with keychain storage, quota and balance queries, and usage normalization that keeps cache tokens. When a separately deployed gateway is still worth running, see [LLM gateway vs LLM router](https://pardn.io/guides/llm-gateway-vs-router/); for an in-process fallback chain on 429 or timeout, see [Getting Started](/getting-started#fall-back-to-another-provider-on-429-or-timeout).

## Adapter groups

| Group | Packages | Wire format |
|---|---|---|
| OpenAI-compatible | `openai`, `deepseek`, `mistral`, `nvidia`, `openrouter`, `ollamacloud`, `compat` | Chat Completions; newer OpenAI generations switch to Responses |
| Cloudflare | `cloudflare` | Workers AI `/ai/run` with a `{model, input}` body sent through an AI Gateway (`cf-aig-gateway-id`); no streaming |
| Anthropic | `claude` | Messages API; `budget_tokens` thinking on 4.5 / 4.1 models, adaptive thinking plus `output_config.effort` on newer ones |
| Google | `gemini` | `:generateContent` with raw JSON Schema tools (`parametersJsonSchema`) and `cachedContents` prefix caching |
| xAI | `grok` | Responses API plus the image endpoints; one package serves `xai` (API key) and `grok` (OAuth), which differ only in the `Authorization` header |
| OAuth proxies | `copilot`, `codex` | Vendor-internal endpoints requiring a session token: `copilot` uses Responses whenever the model's `supported_endpoints` lists `/responses`, Chat Completions when only `/chat/completions` is listed, and `ResponsesAPI` when neither is, `codex` always uses the ChatGPT backend Responses endpoint |
| Local CLI | `claudecode`, `agy` | stream-JSON over stdin/stdout (`claude -p`, `agy --input-format stream-json`), one process per session, text-protocol tool calls through `texttool` |

`agy` uses the CLI's headless stream-json mode rather than ACP (`agy acp`) to keep the same packaging as `claudecode`; ACP's streamed thought text has no consumer while the CLI adapters implement `Send` only. See [Antigravity CLI](/core-concepts-agy).

## Cross-cutting principles

| Principle | What it means |
|---|---|
| One-way dependencies | Adapters depend on `core` and the shared helpers (`core/oauth/copilot/response` for `openai`, `codex`, `copilot`, `grok`; `core/oauth/binary/texttool` for `claudecode` and `agy`); `codex`, `copilot`, and `grok` also call their `core/oauth/login` package to refresh tokens. One adapter-to-adapter exception: `codex` reuses the `openai` image helpers |
| Capabilities are interfaces | Streaming, reasoning limits, image, STT, and TTS are optional interfaces rather than flags or config fields |
| Errors carry status | `Send` returns the upstream HTTP status; stream failures wrap into `*llmrouter.StreamError` keeping `Provider` / `Code` / `Body` |
| Read caps live in the contract layer | 64 MiB non-streamed audio body, 8 KiB error body, 512-byte error frame, 64 KiB JSON body, all defined once in `core` |
| Shared HTTP client and timing | `llmrouter.NewHTTPClient` gives a 15-minute timeout; `NewStreamHTTPClient` adds a 15-second response-header timeout for `codex`, `xai`, `grok`, and OAuth login requests; timeouts, poll backoff, and expiry margins are `core` constants shared by every adapter |

## Further reading

- [Full architecture document](https://github.com/pardnchiu/go-llm-router/blob/master/doc/architecture.md): per-module diagrams, the request sequence, OAuth and stream state machines
- [Agent Contract](/core-concepts): the Agent interface and optional capabilities
- [Model Routing](/core-concepts-routing): how `provider@model` resolves
- [Interfaces and Router](/api-reference): exported interfaces and provider packages
