# Removed APIs

Exported symbols that no longer exist, the release that removed them, and what to use instead.

## v1.0.0

v1.0.0 regrouped the provider packages by how they authenticate, merged the three Grok packages into `core/grok`, and swapped the Grok provider names (`grok@` is now the OAuth subscription, `xai@` the API key; `grok-oauth@` is no longer recognized and falls through to the router's compat fallback). Every package below that moved keeps its exports under the new path unless a row says otherwise.

| Symbol | Package | Status | Last present | Replacement |
|---|---|---|---|---|
| `PROVIDER_GROK_OAUTH` | `core` | Removed in v1.0.0 | v0.10.5 | `llmrouter.PROVIDER_GROK` (`grok`, OAuth); the API-key provider is now `llmrouter.PROVIDER_XAI` (`xai`) |
| `Config.EnableClaude` | `core`, `core/router` | Removed in v1.0.0 (renamed) | v0.10.5 | `Config.EnableBinary`, required by both `claude-code@` and `agy@` |
| `New`, `Models`, `Usage`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/grokOauth` (package `grokoauth`) | Removed in v1.0.0 | v0.10.5 | `grok.New` with `Token`, `grok.Models`, `grok.Usage` in `core/grok` |
| `RequestImage` | `core/grok` | Removed in v1.0.0 | v0.10.5 | `(*grok.Agent).GenerateImage` |
| `ResponsesAPI`, `BuildBody`, `ParseSSEStream` | `core/xai` | Removed in v1.0.0 | v0.10.5 | no public replacement; internal to `core/grok` |
| `SupportsXSearch` | `core/xai` | Removed in v1.0.0 (moved) | v0.10.5 | `grok.SupportsXSearch` |
| `Content`, `Output`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/claude` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/claude` |
| `ImageInput`, `ReadImageStream`, `Agent.Name`, `Agent.Send`, `Agent.SendStream`, `Agent.Speak`, `Agent.Transcribe` | `core/openai` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/openai` |
| `Content`, `FunctionCall`, `FunctionResponse`, `InlineData`, `ModelInfos`, `Output`, `Part`, `Agent.Name`, `Agent.Send`, `Agent.SendStream`, `Agent.Speak`, `Agent.Transcribe` | `core/gemini` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/gemini` |
| `VoiceReply` | `core/gemini/summary` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/gemini/summary` |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/deepseek` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/deepseek` |
| `ModelInfos`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/mistral` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/mistral` |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/nvidia` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/nvidia` |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/cloudflare` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/cloudflare` |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/compat` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/compat` |
| `Agent.Decide`, `Agent.Name` | `core/typesafe` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/typesafe` |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/ollamaCloud` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/ollamacloud` |
| `Agent.Decide`, `Agent.Name`, `Agent.Send`, `Agent.SendStream`, `Agent.Speak`, `Agent.Transcribe` | `core/openRouter` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/api_key/openrouter` |
| `CheckBinary`, `Is`, `Agent.Name`, `Agent.Send`, `limitedBuffer.String`, `limitedBuffer.Write` | `core/claudeCode` (package `claudeCode`) | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/oauth/binary/claudecode` (package `claudecode`); the text tool-call protocol is in `core/oauth/binary/texttool` |
| `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/openaiCodex` (package `openaicodex`) | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/oauth/codex` (package `codex`) |
| `ModelInfos`, `Agent.Name`, `Agent.Send`, `Agent.SendStream` | `core/copilot` | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/oauth/copilot` |
| `ConvertInput`, `ConvertOutput`, `ConvertTools`, `Output`, `ToolCall` | `core/copilot/response` (package `copilotResponse`) | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/oauth/copilot/response` (package `response`, alias `oauthcopilotresponse`) |
| `ClearToken`, `DeviceCode`, `EnsureFresh`, `HasToken`, `Load`, `Login`, `LoginWithCallback`, `LoginWithDeviceCode` | `core/oauth/codex` (package `oauthCodex`) | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/oauth/login/codex` (package `codex`, alias `oauthlogincodex`) |
| `ClearToken`, `DeviceCode`, `EnsureFreshSession`, `GopilotAccessToken`, `HasToken`, `Load`, `LoginWithCallback` | `core/oauth/copilot` (package `oauthCopilot`) | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/oauth/login/copilot` (package `copilot`, alias `oauthlogincopilot`) |
| `ClearToken`, `EnsureFresh`, `HasToken`, `Load`, `LoginWithCallback`, `Submit` | `core/oauth/grok` (package `oauthGrok`) | Removed in v1.0.0 (moved) | v0.10.5 | same symbols in `core/oauth/login/grok` (package `grok`, alias `oauthlogingrok`) |

## v0.9.3

| Symbol | Package | Status | Last present | Replacement |
|---|---|---|---|---|
| `Usage` | `core/ollamaCloud` | Removed in v0.9.3 | v0.9.2 | no public replacement; Ollama Cloud reports spend instead of limits since its 2026-08-31 pricing change |

## v0.9.0

v0.9.0 moved provider names into shared constants in `core`; `Name()` output is unchanged.

| Symbol | Package | Status | Last present | Replacement |
|---|---|---|---|---|
| `Prefix` | `core/claude` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLAUDE + "@"` |
| `Prefix` | `core/cloudflare` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLOUDFLARE + "@"` |
| `Prefix` | `core/copilot` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_COPILOT + "@"` |
| `Prefix` | `core/deepseek` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_DEEPSEEK + "@"` |
| `Prefix` | `core/gemini` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GEMINI + "@"` |
| `Prefix` | `core/grok` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK + "@"` |
| `Prefix` | `core/grokOauth` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK_OAUTH + "@"` |
| `Prefix` | `core/mistral` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_MISTRAL + "@"` |
| `Prefix` | `core/nvidia` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_NVIDIA + "@"` |
| `Prefix` | `core/ollamaCloud` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OLLAMA_CLOUD + "@"` |
| `Prefix` | `core/openRouter` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENROUTER + "@"` |
| `Prefix` | `core/openai` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENAI + "@"` |
| `Prefix` | `core/openaiCodex` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CODEX + "@"` |

## v0.5.3

| Symbol | Package | Status | Last present | Replacement |
|---|---|---|---|---|
| `ImageOptions` | `core/openaiCodex` | Removed in v0.5.3 | v0.5.2 | `llmrouter.ImageOptions` through `ImageAgent.GenerateImage`, shared by every image provider |

## v0.3.0

v0.3.0 replaced string reasoning levels with the typed `llmrouter.Reasoning`; the string helpers were removed with it.

| Symbol | Package | Status | Last present | Replacement |
|---|---|---|---|---|
| `ReasoningDisabled` | `core` | Removed in v0.3.0 | v0.2.0 | compare with `ReasoningNone` |
| `ClampReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ClampReasoning` |
| `FloorReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ClampReasoning` |
| `MinReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits` (low bound) |
| `MaxReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits` (high bound) |
| `SupportReasoningEffort` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent` type assertion |
| `SupportsReasoningSwitch` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent` type assertion |
| `GetThinkingType` | `core` | Removed in v0.3.0 | v0.2.0 | no public replacement; each adapter maps `Reasoning` internally |
| `GetThinkingConfig` | `core` | Removed in v0.3.0 | v0.2.0 | no public replacement; each adapter maps `Reasoning` internally |
| `ThinkingBudget` | `core` | Removed in v0.3.0 | v0.2.0 | no public replacement; each adapter maps `Reasoning` internally |
| `RateLimitCooldown` | `core` | Removed in v0.3.0 | v0.2.0 | no public replacement |

## Related

- [Reasoning Levels](/core-concepts-reasoning)
- [Release Notes](/released/)
