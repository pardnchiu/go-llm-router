# Provider Credentials

Which `router.Config` fields each provider prefix needs.

## router.Config

The library reads no environment variables; callers pass every credential in.

```go
type Config struct {
	Name    string // provider@model
	APIKey  string
	Token   any    // *llmrouter.CopilotToken / *llmrouter.CodexToken / *llmrouter.GrokToken
	BaseURL string // compat endpoint
	AccountID string // cloudflare
	GatewayID string // cloudflare
	EnableBinary bool   // claude-code, agy
	StateDir     string // claude-code, agy
}
```

## Required fields per provider

| Prefix | Required | Notes |
|---|---|---|
| `claude-code@` | `EnableBinary: true` | Needs a logged-in `claude` CLI on `PATH`; optional `StateDir` persists sessions. Without `EnableBinary`, `New` returns `[Denied] claudecode: New: EnableBinary is required` |
| `agy@` | `EnableBinary: true` | Needs the Antigravity CLI `agy` on `PATH`, logged in; optional `StateDir` persists sessions. Text only, images are dropped. Without `EnableBinary`, `New` returns `[Denied] agy: New: EnableBinary is required` |
| `codex@` | `Token` (`*llmrouter.CodexToken`) | Sends the `ChatGPT-Account-Id` header; a missing token returns `[Invalid] codex: New: Token is required` |
| `grok@` | `Token` (`*llmrouter.GrokToken`) | xAI OAuth subscription |
| `copilot@` | `Token` (`*llmrouter.CopilotToken`) | Additionally exchanges a short-lived session token |
| `claude@` | `APIKey` | — |
| `openai@` | `APIKey` | Newer generations switch to the Responses API automatically |
| `gemini@` | `APIKey` | Creates `cachedContents` once a prefix reaches 4096 tokens |
| `xai@` | `APIKey` | console.x.ai API key; same package as `grok@`. With neither `APIKey` nor `Token`, `New` returns `[Invalid] grok: New: APIKey or Token is required` |
| `deepseek@` | `APIKey` | — |
| `mistral@` | `APIKey` | — |
| `nvidia@` | `APIKey` | — |
| `ollama-cloud@` | `APIKey` | — |
| `openrouter@` | `APIKey` | — |
| `cloudflare@` | `APIKey` + `AccountID` | Runs through AI Gateway; optional `GatewayID` defaults to `default` |
| `compat@` / `compat[name]@` | `BaseURL` | An empty `BaseURL` defaults to `http://localhost:11434/v1`; `APIKey` is optional and, when empty, no `Authorization` header is sent |
| `typesafe@` | `APIKey` | Built with `router.NewDecision`, not `router.New`; keys come from `console.typesafe.ai/keys` |

## Related

- [Claude Code CLI](/core-concepts-claude-code): `EnableBinary` and `StateDir`
- [OAuth Tokens](/configuration-oauth): obtaining `Token` for Copilot, Codex, and Grok
- [Custom Endpoints](/configuration-endpoints): `BaseURL`, `AccountID`, `GatewayID` examples
