# Tool Calls

How to declare tools and return tool results across every provider.

## Declaring tools

Tool definitions use the OpenAI shape, with `Parameters` as `json.RawMessage` so a JSON Schema goes in verbatim:

```go
tools := []llmrouter.Tool{{
	Type: "function",
	Function: llmrouter.ToolFunction{
		Name:        "get_weather",
		Description: "Get the current weather for a city",
		Parameters:  json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`),
	},
}}
```

## Returning results

Results come back as `Role: "tool"` plus `ToolCallID`, where `ToolCallID` is the `ToolCall.ID` from the assistant turn, passed back unchanged. Gemini has no call IDs of its own: the adapter sets `ToolCall.ID` to the function name and sends `ToolCallID` back as the `functionResponse` name. Gemini additionally attaches `ToolCall.ThoughtSignature`, which **must be echoed back verbatim** or the next turn is rejected. Gemini rebuilds each call's arguments from `Arguments`; when `Arguments` or a tool's `Parameters` is not valid JSON, `Send` / `SendStream` return `[Invalid] gemini: tool call ... arguments` / `tool ... parameters` before any request is sent, while empty values pass through.

## Server-side tools: X search

`x_search` is a tool that runs on xAI's side. During one request, Grok can search X by keyword or meaning, look up users, and read whole threads, then answer with what it found. Your code never executes it and never sees a tool call for it.

| Item | Behavior |
|---|---|
| Providers | `xai` (API key) and `grok` (OAuth) |
| Models | Every `grok-*` chat model; `imagine` image and video models are excluded (`grok.SupportsXSearch`) |
| When it is attached | Only when the request already declares at least one function tool; a request without tools sends none |
| What you receive | The final answer text and your own function calls; search steps arrive as `custom_tool_call` items, which both `Send` and `SendStream` drop |
| Cost | xAI bills each search separately from tokens, and one question can trigger many: a single test question made 3 to 27 searches depending on the model |
| Turning it off | No option yet; send the request without tools, or use a provider other than Grok |

```go
agent, _ := router.New(router.Config{
	Name:   "xai@grok-4.3",
	APIKey: os.Getenv("XAI_API_KEY"),
})
out, _, _ := agent.Send(ctx, []llmrouter.Message{
	{Role: "user", Content: "What did @xai post this week?"},
}, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`tools` is any non-empty function tool list, such as the `get_weather` example above; its presence is what attaches `x_search`.

## Native tool: search_web on agy

`search_web` is a native tool of the `agy` CLI. Every `agy@` agent can call it, with or without `toolDefs`, and it runs inside the CLI, so your code neither executes it nor receives its calls.

| Item | Behavior |
|---|---|
| Provider | `agy` only |
| When available | Always; both the plain agent and the tool agent declare `search_web` |
| When it is used | Every web search, and any answer that needs current or external information no tool in `toolDefs` provides |
| Your own search tools | A web-search tool in `toolDefs` or named in the system prompt is replaced by `search_web` and is never returned as a `ToolCall` |
| Order | When a reply also calls your tools, the searches finish first |
| What you receive | The final text and your own tool calls; `search_web` steps are not returned |
| Turning it off | No option; use a provider other than `agy` |

## CLI providers

`claude-code` and `agy` take the same `Tool` definitions and return the same `ToolCall` shape, but the CLI never sees them as native tools: they are rendered into a text protocol and parsed back out of the reply. See [Claude Code Tool Calls](/core-concepts-claude-code-tools).

## Related

- [Message Types](/api-reference-messages): `Tool`, `ToolCall`, `ToolCallFunction` fields
- [Streaming](/core-concepts-streaming): tool calls arriving as `tool_call` events
