# Claude Code Tool Calls

How `claude-code@` and `agy@` turn `toolDefs` into a text protocol and parse tool calls back out of the CLI's reply, since neither CLI exposes your tools natively. Both use the shared `core/oauth/binary/texttool` package.

## What the model sees

Each provider builds its prompt from `texttool`: `prompts/base.md` (follow the `<system_prompt>` block, reply in plain text) with a `{.DEFAULT_TOOL}` placeholder the provider fills with its native-tool line, plus `prompts/protocol.md` when tools are present. `claude-code` fills in "You have no native tools." and passes the prompt as `--system-prompt`; `agy` fills in its `search_web` rule and writes the prompt into its generated agent files.

When `toolDefs` is non-empty, the process starts with the tool prompt and the first turn carries a `<tools>` block:

```text
<tools>
names: read_file, search_web, find_tools
find_tools: {"name":"find_tools","description":"...","parameters":{...}}
</tools>
```

Only tool names are listed. The one exception is a tool named `find_tools`: its full definition is included, and the prompt tells the model to call `find_tools` with `{"query": "select:NAME[,NAME]"}` (or keywords) to fetch a schema before calling any other tool. Declare a `find_tools` tool that returns the requested schemas when you pass more than a handful of tools. When the tool list changes between turns, a new `<tools>` block is sent and replaces the old one.

To make chosen tools usable without a `find_tools` round trip, name them with `llmrouter.WithPreloadTools`; their full definitions are inlined next to `find_tools`:

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})
```

Names that are not in `toolDefs` are ignored, and an empty list leaves `ctx` unchanged.

Later turns arrive as `<user>`, `<assistant>`, `<system>`, and `<tool_result name="...">` blocks; earlier assistant tool calls are replayed as `<tool_call>` lines. `texttool.WriteInitial` and `texttool.WriteMessages` render these blocks through a `Writer` interface (`WriteText`, `WriteImage`), so each provider decides how images are sent: `claude-code` forwards them as image blocks, `agy` replaces them with text.

The protocol prompt also tells the model that every block in a reply runs as written: later text in the same reply cannot retract or correct a call, so a mistake is fixed after its `<tool_result>` arrives. Blocks inside code fences or backticks are shown as text and do not run.

## Native search_web on agy

`agy` keeps one native tool, `search_web`. Its prompt tells the model to call `search_web` natively, never inside a `<tool_call>` block, and to use it for every web search: it replaces any web-search tool listed in `<tools>` or named in the system prompt, and those are never called through `<tool_call>`. When a reply also needs `<tool_call>` blocks, the searches run first. You never see `search_web` calls; only the final text and your own tool calls come back.

## Call formats accepted

The model is told to answer with:

```text
<tool_call name="read_file">{"path": "README.md"}</tool_call>
```

The parser also accepts the shapes models produce on their own:

| Shape | Arguments |
|---|---|
| `<tool_call name="X">{json}</tool_call>` | the JSON body as-is (unescaped raw control characters `< 0x20` inside JSON string values are automatically escaped as `\uXXXX` unless preceded by `\`); a body that contains closing tags is still read whole; `</tool_call>` may be omitted when the JSON body is complete and is followed by the end of the reply or the next opening tag |
| `<invoke name="X">` with `<parameter name="k">v</parameter>` children | rebuilt as a JSON object; each value is JSON-decoded when possible, otherwise kept as a string |
| `<invoke_tool name="X">` with parameters | same as `invoke` |
| `<invoke_tool>` with `name` and `arguments` parameters | name and arguments read from those parameters |

Namespace-prefixed tags (`<ns:invoke>`) and a `</parameter_name>` closing tag are accepted too. Opening tags also accept any whitespace (including a line break) before `name=` and optional whitespace with `:` in place of `>` after the name (such as `<tool_call name="X":{json}`). Any of these tags may carry either a JSON body or `<parameter>` children.

## What is not a call

| Case | Result |
|---|---|
| A tag inside a fenced code block or inline code | kept as text |
| `<tool_call name="x">{}</tool_call>` | dropped (a placeholder, not a call) |
| A call with an empty name | dropped |
| An empty body | arguments become `{}` |
| A tag with no closing tag, unless its complete JSON body ends the reply or is followed by the next opening tag | it and all text after it kept as text |

## Resulting Output

`texttool.ParseReply` turns the reply into the `Output` message. Each parsed call becomes a `ToolCall` with `Type: "function"` and an ID `call_` + 24 hex characters, and `FinishReason` is `tool_calls`. Text outside the call blocks stays in `Content`.

When at least one call was parsed, that leftover text is adjusted: `Content` is cleared if it still contains protocol tags (a stray `</tool_call>`, a fenced or self-closing call block), and set to `Processing` if it is only empty tag pairs. A reply with neither text nor calls returns `texttool.ErrEmptyReply`, wrapped as `claude: [Upstream] reply: neither an answer nor tool calls` (or `agy: ...`).

## Related

- [Claude Code CLI](/core-concepts-claude-code): requirements and process lifecycle
- [Antigravity CLI](/core-concepts-agy): requirements and process lifecycle for `agy`
- [Tool Calls](/core-concepts-tool-calls): the shared tool and result shape
