# Balance and Quota

Which provider packages expose a `Usage` function and which `UsageRemaining` fields each one fills.

## Signature

Every package below exports the same function:

```go
func Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error)
```

```go
type UsageRemaining struct {
	FiveHour *float64 `json:"five_hour,omitempty"` // percentage left in the 5-hour window
	Week     *float64 `json:"week,omitempty"`      // percentage left in the weekly window
	Balance  *float64 `json:"balance,omitempty"`   // account balance or credits left
	Total    *float64 `json:"total,omitempty"`     // percentage left of the overall quota
}
```

Each provider sets only the fields it reports; the rest stay `nil`, so check a field before dereferencing it.

## Fields per package

| Package | Credentials | Fields set |
|---|---|---|
| `core/oauth/binary/claudecode` | none (uses the logged-in `claude` CLI) | `FiveHour` / `Week` = `100 -` the `Current session` / `Current week (all models)` percentage from `claude -p /usage` |
| `core/oauth/binary/agy` | `Model` (uses the logged-in `agy` CLI) | `FiveHour` / `Week` = `Five Hour Limit Remaining` / `Weekly Limit Remaining` from `agy -p /usage`, read from the quota group of `Model`: `Gemini Models` for `gemini*` models, `Claude and GPT models` otherwise |
| `core/oauth/codex` | `APIKey`, optional `AccountID` | `FiveHour` / `Week` = `100 - used_percent` of the primary / secondary rate-limit window |
| `core/grok` | `APIKey` (the OAuth access token; an xAI console API key is not accepted) | `Total` = remaining credit percentage |
| `core/oauth/copilot` | `Token` | `Total` = `percent_remaining` of `chat`, or of `premium_interactions` when the chat entitlement is 0 |
| `core/api_key/openrouter` | `APIKey` | `Balance` = `total_credits - total_usage` |
| `core/api_key/deepseek` | `APIKey` | `Balance` = first `balance_infos[].total_balance` |

Each Go package name is the last path element (`claudecode`, `agy`, `codex`, `grok`, `copilot`, `openrouter`, `deepseek`). A missing credential returns an error before any request is sent. `claudecode.Usage` returns an error when the CLI is missing or its output has no subscription limits; `agy.Usage` returns `[Invalid] agy: Usage: Model is required to pick the quota group` without `Model`, `[Not found]` when `agy` is not on `PATH`, and `[Upstream]` when the output lacks either limit of the group. `Usage` in `core/ollamaCloud` was removed in v0.9.3; see [Removed APIs](/api-reference-removed).

## Example

```go
remaining, err := codex.Usage(ctx, llmrouter.Config{APIKey: token.AccessToken, AccountID: token.AccountID})
if err != nil {
	return err
}
if remaining.FiveHour != nil && remaining.Week != nil {
	fmt.Printf("5h: %.0f%% left, week: %.0f%% left\n", *remaining.FiveHour, *remaining.Week)
}
```

## Related

- [Usage Normalization](/core-concepts-usage): per-request token counters
- [Interfaces and Router](/api-reference#provider-packages): per-package exports
