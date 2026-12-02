# Antigravity CLI

How the `agy@` provider drives the locally installed Antigravity CLI as a model backend, and how it keeps one CLI process per conversation.

## Requirements

The `agy` binary must be on `PATH` and already logged in (run `agy` once). The provider is opt-in: `router.New` fails unless `EnableBinary` is `true`, the same switch `claude-code` uses.

```go
agent, err := router.New(router.Config{
	Name:         "agy@gemini-4-hydrogen",
	EnableBinary: true,
	StateDir:     filepath.Join(home, ".myapp", "sessions"),
})
```

| Field | Effect |
|---|---|
| `Name` | `agy@<model>`; the model is passed to `agy --model` unchanged. Use a base ID from `agy.Models` and let the reasoning level pick the effort (see below) |
| `EnableBinary` | required; `false` returns `[Denied] agy: New: EnableBinary is required` |
| `StateDir` | optional; enables resuming a conversation after the process restarts (see below) |

`agy.CheckBinary()` reports a missing CLI (`[Not found] agy: CLI not in PATH ...`) before anything runs, and `agy.Is(name)` tells whether a `provider@model` name belongs to this provider. The agent implements only `Send`: there is no `SendStream`, `ReasoningLimits`, image, or audio support, the `Mode` argument is ignored, and the returned status code is always `0`.

## Process per conversation

Every process runs `agy --agent <name> --input-format stream-json --output-format stream-json --disable-slash-commands --model <model>` in a generated workspace under the OS temp directory (`go-llm-router-agy/<hash>/`). The workspace holds two custom agents, `.agents/agents/go-llm-router-plain.md` and `.agents/agents/go-llm-router-tool.md`; `go-llm-router-tool` is used whenever `toolDefs` is non-empty. Both set `excludeDefaultComponents: true`, do not inherit customizations or MCP servers, and expose only the CLI's native `search_web` tool. `--disable-slash-commands` makes user text that starts with `/` reach the model as text instead of running a CLI command. Leading `system` messages are joined and sent as a `<system_prompt>` block in the first user turn.

| Context | Behavior |
|---|---|
| No session ID | A fresh process per `Send`; the full history is sent, then the process exits and its conversation is deleted |
| `WithSessionID` set | One long-lived process per session, model, system prompt, and whether `toolDefs` is non-empty. Later calls send only the messages added since the previous turn |

The reuse rules match `claude-code`: the process is reused while the history the caller sends still starts with what was already sent, or, if earlier history was rewritten, while the latest answer is still present, in which case only the messages after it are sent. A changed reasoning level or diverged history starts a fresh conversation with the full history. An idle process is stopped after 15 minutes.

## Resume and cleanup

With a session ID and a non-empty `StateDir`, the conversation is persisted: the CLI's conversation ID and the sent-history fingerprints are written to `<StateDir>/<sessionID>/.agy/<slot>.json`. After your program restarts, the next call starts `agy` with `--conversation <id>` instead of resending the history. If the resumed turn fails, it starts fresh once with the full history. A state file owned by another live process is ignored. `WithCacheTTL` is not read; persistence depends only on `StateDir`.

Closing a conversation runs `agy conversations clean --yes <id>` and then deletes `~/.gemini/antigravity-cli/brain/<id>`, because `clean` leaves that directory (which holds the transcript, including thinking text) behind. Closing happens after a sessionless `Send`, when a fresh conversation replaces an old one, after a failed turn (which also deletes the state file), and when an idle process is reaped without `StateDir`. With `StateDir`, reaping only stops the process so the conversation stays resumable.

## Reasoning and output mapping

The reasoning level picks a target effort, then the nearest effort the model publishes in `agy models` (IDs ending in `-low` ... `-max` are grouped under their base ID) is sent as `--effort`: the highest published effort at or below the target, or the lowest one when none is. A model with no effort variants gets no `--effort` flag.

| `Reasoning` | Target effort |
|---|---|
| `ReasoningMedium` | `medium` |
| `ReasoningHigh` | `high` |
| `ReasoningXHigh` | `xhigh` |
| `ReasoningMax` | `max` |
| any other level | `low` |

The CLI's `result` event becomes one `Output` choice; a status other than `SUCCESS` returns `[Upstream] agy: status <status>: <error>`. Usage is the sum of every `step_update` event in state `DONE` for this turn: `input_tokens`, `output_tokens`, and `cache_read_tokens` fill `Usage.Input`, `Output`, and `CacheRead`, and `CacheCreate` stays `0`. The `result` event's own usage is cumulative over the whole conversation, so it is not used. `output_tokens` already includes thinking tokens; the CLI never emits thinking text, so there is no reasoning content. A canceled context kills the process and returns `[Canceled] agy: turn: ...`. The CLI accepts text only: every image part becomes the text `[image omitted: agy accepts text input only]`.

## Models and quota

`agy.Models(ctx, config)` runs `agy models` once per program and returns the base model IDs with effort suffixes removed. `agy.Usage(ctx, config)` runs `agy -p /usage` and returns the 5-hour and weekly remaining percentages for the quota group of `config.Model`: IDs starting with `gemini` read `Gemini Models`, every other ID reads `Claude and GPT models`. An empty `Model` returns an `[Invalid]` error.

## Why stream-json, not ACP

`agy` also ships an Agent Client Protocol server (`agy acp`), but this provider deliberately drives the headless stream-json mode instead.

- **Consistency**: it keeps the same packaging as `claude-code` (one stream-json process per session, the shared `texttool` protocol, `Send` only), so both CLI providers are developed and maintained as one pattern; Claude Code has no native ACP.
- **No consumer for ACP's extra**: ACP's main addition is streamed thought text (`agent_thought_chunk`), which has nowhere to go while the CLI providers expose no `SendStream`. Switching to ACP is worth revisiting only when that changes.

## Related

- [Claude Code Tool Calls](/core-concepts-claude-code-tools): the shared text tool protocol and the native `search_web` rule
- [Claude Code CLI](/core-concepts-claude-code): the other CLI-backed provider
- [Session Cache Keys](/core-concepts-sessions): `WithSessionID`
- [Balance and Quota](/configuration-quota): `agy.Usage` subscription limits
