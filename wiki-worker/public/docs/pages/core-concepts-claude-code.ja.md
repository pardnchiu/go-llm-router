# Claude Code CLI

`claude-code@` プロバイダーが、ローカルにインストールされた Claude Code CLI をモデルのバックエンドとして動かす仕組みと、会話ごとに 1 つの CLI プロセスを維持する方法を説明します。

## 要件

`claude` バイナリが `PATH` 上にあり、ログイン済みである必要があります（一度 `claude` を実行してください）。このプロバイダーはオプトインです。`EnableBinary` が `true` でない限り `router.New` は失敗します。[`agy`](/ja/core-concepts-agy) と同じスイッチです。

```go
agent, err := router.New(router.Config{
	Name:         "claude-code@sonnet",
	EnableBinary: true,
	StateDir:     filepath.Join(home, ".myapp", "sessions"),
})
```

| フィールド | 効果 |
|---|---|
| `Name` | `claude-code@<model>`。モデルはそのまま `claude --model` に渡されます |
| `EnableBinary` | 必須。`false` の場合は `[Denied] claudecode: New: EnableBinary is required` を返します |
| `StateDir` | 任意。プロセスの再起動後に会話を再開できるようにします（後述） |

`claudecode.CheckBinary()` は実行前に CLI がないことを報告し、`claudecode.Is(name)` は `provider@model` の名前がこのプロバイダーのものかどうかを判定します。agent が実装するのは `Send` だけです。`SendStream`、`ReasoningLimits`、画像、音声には対応しておらず、`Mode` 引数は無視されます。

## 会話ごとのプロセス

各リクエストは OS の一時ディレクトリで、組み込みツール、MCP サーバー、プロジェクト設定を無効にした（`--tools ""`、`--strict-mcp-config`、`--safe-mode`）stream-JSON モードの `claude -p` を実行します。先頭の `system` メッセージは結合され、最初の user ターンの `<system_prompt>` ブロックとして送られます。CLI 自体の `--system-prompt` は共通の `texttool` のベースプロンプトで、`<system_prompt>` ブロックに従うこと、プレーンテキストで返答すること、そして "You have no native tools." を伝えます。`toolDefs` がある場合はツールのプロトコルが追加されます（[Claude Code のツール呼び出し](/ja/core-concepts-claude-code-tools) を参照）。

| context | 動作 |
|---|---|
| セッション ID なし | `Send` ごとに `--no-session-persistence` 付きの新しいプロセスを起動します。履歴全体を送り、終了後にプロセスは終了します |
| `WithSessionID` を設定 | セッション、モデル、システムプロンプト、`toolDefs` が空でないかどうかの組み合わせごとに 1 つの常駐プロセスを使います。以降の呼び出しでは、前のターン以降に追加されたメッセージだけを送ります |

呼び出し側が送る履歴が、すでに送った内容で始まっている限り、プロセスは再利用されます。呼び出し側が以前の履歴を書き換えても最新の回答を残している場合は、その回答以降のメッセージだけが送られます。推論レベルが変わった場合や履歴が食い違った場合は、履歴全体を送ってプロセスを再起動します。システムプロンプトが変わった場合や、ツールありとツールなしを切り替えた場合は別のプロセスが選ばれ、そのプロセスは履歴全体から始まります。アイドル状態のプロセスは 15 分後に停止します。

## プロンプトキャッシュと再開

`llmrouter.WithCacheTTL(ctx, "1h")` はプロセスに `CLAUDE_CODE_PROMPT_CACHE_TTL=1h` を設定します。それ以外の値や未指定の場合は `5m` を使います。TTL を変えるとプロセスは再起動します。

セッション ID、`1h` の TTL、空でない `StateDir` がそろうと、会話は永続化されます。プロセスに Claude Code のセッション ID が割り当てられ、その状態が `<StateDir>/<sessionID>/.claude_code/<slot>.json` に書き込まれます。プログラムの再起動後、次の呼び出しは履歴を再送する代わりに `--resume` でそのセッションを再開します。再開したターンが失敗した場合は、履歴全体で一度だけ新規に始め直します。生きている別のプロセスが所有する状態ファイルは無視され、ターンが失敗するとファイルは削除されます。

## 推論と出力の対応付け

| `Reasoning` | `--effort` |
|---|---|
| `ReasoningMedium` | `medium` |
| `ReasoningHigh` | `high` |
| `ReasoningXHigh` | `xhigh` |
| `ReasoningMax` | `max` |
| その他のレベル | `low` |

CLI の `result` 行は 1 つの `Output` の choice になります。`input_tokens`、`output_tokens`、`cache_read_input_tokens`、`cache_creation_input_tokens` がそれぞれ `Usage.Input`、`Output`、`CacheRead`、`CacheCreate` を埋めます。`is_error` の result は `api_error_status` をステータスコードとして返し、成功したターンはステータスコード `0` を返します。context がキャンセルされるとプロセスを終了させて `ctx.Err()` を返します。base64 の `data:image/...` URL または `http(s)` URL を持つ画像パートは画像ブロックとして転送され、それ以外の画像 URL は `[image omitted: unsupported image URL]` というテキストになります。

## 関連ページ

- [Claude Code のツール呼び出し](/ja/core-concepts-claude-code-tools): ネイティブのツール対応なしでツールを動かす仕組み
- [セッションキャッシュキー](/ja/core-concepts-sessions): `WithSessionID` と `WithCacheTTL`
- [Antigravity CLI](/ja/core-concepts-agy): もう 1 つの CLI ベースのプロバイダー
- [残高とクォータ](/ja/configuration-quota): `claudecode.Usage` によるサブスクリプションの上限
