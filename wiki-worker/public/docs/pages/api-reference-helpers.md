# Helpers

Standalone helper functions outside the Agent interfaces.

## HTTP and model checks

| Symbol | Signature | Description |
|---|---|---|
| `NewHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong` (15-minute) overall timeout |
| `NewStreamHTTPClient` | `func() *http.Client` | `TimeoutHTTPLong` overall timeout plus a `TimeoutHTTPShort` (15-second) response-header timeout on a clone of `http.DefaultTransport`; used by `codex`, `grok` / `xai`, and the Codex / Grok OAuth requests |
| `SupportTemperature` | `func(providerName, model string) bool` | Claude, the `gpt-5` family, `deepseek-reasoner`, and Gemini previews reject it |
| `ResponsesAPI` | `func(providerName, model string) bool` | Chooses Responses over Chat Completions; on the `openai` Responses path, system messages are sent as a leading `developer` input item; for `copilot` it applies only when the model's `supported_endpoints` lists neither `/responses` nor `/chat/completions` |
| `summary.VoiceReply` (`core/api_key/gemini/summary`) | `func(ctx context.Context, text string) (string, error)` | Compresses text over 320 characters into a speakable reply via Gemini |

## Timing constants

| Symbol | Value | Used for |
|---|---|---|
| `TimeoutHTTPShort` | 15 s | Response-header timeout, model listing / usage queries, OAuth callback server read / write, Copilot model lookup and device-flow polling client |
| `TimeoutHTTPLong` | 15 min | Overall timeout of request clients |
| `TimeoutWait` | 10 min | Upper bound of device code polling (Codex, Copilot) and the Gemini stream idle window |
| `IntervalBackoff` | 5 s | Device code poll interval when the server sends none, and the step added on Copilot `slow_down` |
| `ExpiryToken` | 1 h | Codex / Grok token lifetime when the token response has no `expires_in`, and the Gemini context-cache TTL |
| `ExpirySafety` | 60 s | Margin before expiry at which tokens refresh and Gemini caches are treated as expired |

## Session

| Symbol | Signature | Description |
|---|---|---|
| `WithSessionID` | `func(ctx context.Context, id string) context.Context` | Attaches a trimmed session ID; an empty ID returns `ctx` unchanged |
| `SessionID` | `func(ctx context.Context) string` | The attached ID, or `""` |
| `SessionUUID` | `func(ctx context.Context) string` | SHA-256 of the ID formatted as a UUID; `""` when no ID is attached |
| `WithCacheTTL` | `func(ctx context.Context, ttl string) context.Context` | Attaches a trimmed prompt-cache TTL such as `"1h"`; an empty value returns `ctx` unchanged |
| `CacheTTL` | `func(ctx context.Context) string` | The attached TTL, or `""` |

## Temperature

| Symbol | Signature | Description |
|---|---|---|
| `Temperature` | `int` | `TemperatureNone`, `TemperatureLow`, `TemperatureMedium`, `TemperatureHigh` |
| `WithTemperature` | `func(ctx context.Context, t Temperature) context.Context` | Attaches a temperature override for the request |
| `ApplyTemperature` | `func(ctx context.Context, body map[string]any)` | Rewrites or removes `body["temperature"]` from the context; does nothing when the body has no `temperature` |
| `TEMPERATURE_LOW` / `TEMPERATURE_MEDIUM` / `TEMPERATURE_HIGH` | `const` | 0.3 (provider default) / 0.7 / 0.9 |

## App identity and User-Agent

Process-wide application identity applied to API-key provider requests.

| Symbol | Signature / Value | Description |
|---|---|---|
| `DEFAULT_APP_NAME` | `"pardnchiu/go-llm-router"` | Default `App.Name` when `SetApp` has not been called |
| `DEFAULT_APP_URL` | `"https://github.com/pardnchiu/go-llm-router"` | Default `App.URL` when `SetApp` has not been called |
| `App` | `struct { Name, URL string }` | Application identity returned by `CurrentApp` |
| `SetApp` | `func(name, url string)` | Atomically sets the process-wide `App` identity (trimmed); an empty `name` is ignored |
| `CurrentApp` | `func() App` | Returns the configured `App`, or `{DEFAULT_APP_NAME, DEFAULT_APP_URL}` by default |
| `WithUserAgent` | `func(client *http.Client) *http.Client` | Returns a shallow copy of `client` whose transport sets `User-Agent` to `CurrentApp().Name` when the request has no `User-Agent` header |

- API-key providers (`claude`, `openai`, `gemini`, `deepseek`, `mistral`, `nvidia`, `ollamacloud`, `cloudflare`, `compat`, `typesafe`, and `xai` API-key mode in `core/grok`) wrap their HTTP clients with `WithUserAgent`.
- `openrouter` sets `User-Agent`, `X-OpenRouter-Title`, and `HTTP-Referer` (when `App.URL` is non-empty) on chat, model listing, and usage requests.
- OAuth token providers (`codex`, `copilot`, and `grok` OAuth mode) do not use `WithUserAgent`.

## Request helpers

| Symbol | Signature | Description |
|---|---|---|
| `WithPreloadTools` | `func(ctx context.Context, names []string) context.Context` | Tool names whose schemas `claude-code` and `agy` inline up front; an empty list returns `ctx` unchanged |
| `PreloadTools` | `func(ctx context.Context) []string` | The attached names, or `nil` |
| `StripReasoning` | `func(messages []Message) []Message` | Copy of `messages` with `ReasoningContent` cleared; OpenAI-compatible providers and `copilot` send through it |

## Related

- [Session Cache Keys](/core-concepts-sessions): which providers use the key and the TTL
- [Temperature Override](/core-concepts-temperature): which providers send `temperature`
