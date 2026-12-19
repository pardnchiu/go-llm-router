# Usage Normalization

How vendor-specific token counters fold into one `Usage` shape.

## The Usage shape

Vendors name token fields differently: the OpenAI family uses `prompt_tokens` / `completion_tokens`, Anthropic uses `input_tokens` / `output_tokens`, and cache fields diverge further. `Usage.UnmarshalJSON` folds them into one shape:

```go
type Usage struct {
	Input       int
	Output      int
	CacheCreate int
	CacheRead   int
}
```

## Cache accounting

`prompt_tokens_details.cached_tokens` is subtracted from `Input` and folded into `CacheRead`, so a cache hit is never counted twice. Responses-API adapters (`input_tokens_details.cached_tokens`) and Gemini (`cachedContentTokenCount`) apply the same subtraction.

## CLI providers

The CLI-backed providers read usage from the CLI's stream-JSON output instead of an HTTP body. `claude-code` maps the `result` line's `input_tokens`, `output_tokens`, `cache_read_input_tokens`, and `cache_creation_input_tokens` onto all four fields. `agy` sums the per-step usage of every `step_update` event in state `DONE` for the turn, because its `result` usage is cumulative over the whole conversation; it fills `Input`, `Output` (thinking included), and `CacheRead`, and `CacheCreate` stays `0`.

## Reasoning tokens

Gemini reports thinking tokens separately as `thoughtsTokenCount`; it is added to `Output` together with `candidatesTokenCount`, in both `Send` and `SendStream`.

## Related

- [Balance and Quota](/configuration-quota): account-level remaining credit
- [Message Types](/api-reference-messages): where `Usage` sits in `Output`
