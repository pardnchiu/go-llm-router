# Antigravity CLI

`agy@` プロバイダーが、ローカルにインストールされた Antigravity CLI をモデルのバックエンドとして動かす仕組みと、会話ごとに 1 つの CLI プロセスを維持する方法を説明します。

## 要件

`agy` バイナリが `PATH` 上にあり、ログイン済みである必要があります（一度 `agy` を実行してください）。このプロバイダーはオプトインです。`EnableBinary` が `true` でない限り `router.New` は失敗します。`claude-code` と同じスイッチです。

```go
agent, err := router.New(router.Config{
	Name:         "agy@gemini-4-hydrogen",
	EnableBinary: true,
	StateDir:     filepath.Join(home, ".myapp", "sessions"),
})
```

| フィールド | 効果 |
|---|---|
| `Name` | `agy@<model>`。モデルはそのまま `agy --model` に渡されます。`agy.Models` のベース ID を使い、エフォートは推論レベルに選ばせてください（後述） |
| `EnableBinary` | 必須。`false` の場合は `[Denied] agy: New: EnableBinary is required` を返します |
| `StateDir` | 任意。プロセスの再起動後に会話を再開できるようにします（後述） |

`agy.CheckBinary()` は実行前に CLI がないこと（`[Not found] agy: CLI not in PATH ...`）を報告し、`agy.Is(name)` は `provider@model` の名前がこのプロバイダーのものかどうかを判定します。agent が実装するのは `Send` だけです。`SendStream`、`ReasoningLimits`、画像、音声には対応しておらず、`Mode` 引数は無視され、返されるステータスコードは常に `0` です。

## 会話ごとのプロセス

各プロセスは、OS の一時ディレクトリ配下に生成したワークスペース（`go-llm-router-agy/<hash>/`）で `agy --agent <name> --input-format stream-json --output-format stream-json --disable-slash-commands --model <model>` を実行します。ワークスペースには 2 つのカスタム agent、`.agents/agents/go-llm-router-plain.md` と `.agents/agents/go-llm-router-tool.md` があり、`toolDefs` が空でない場合は `go-llm-router-tool` を使います。どちらも `excludeDefaultComponents: true` を設定し、カスタマイズや MCP サーバーを継承せず、CLI のネイティブツール `search_web` だけを公開します。`--disable-slash-commands` により、`/` で始まるユーザーのテキストは CLI のコマンドとして実行されず、テキストとしてモデルに届きます。先頭の `system` メッセージは結合され、最初の user ターンの `<system_prompt>` ブロックとして送られます。

| context | 動作 |
|---|---|
| セッション ID なし | `Send` ごとに新しいプロセスを起動します。履歴全体を送った後、プロセスは終了し、その会話は削除されます |
| `WithSessionID` を設定 | セッション、モデル、システムプロンプト、`toolDefs` が空でないかどうかの組み合わせごとに 1 つの常駐プロセスを使います。以降の呼び出しでは、前のターン以降に追加されたメッセージだけを送ります |

再利用のルールは `claude-code` と同じです。呼び出し側が送る履歴が、すでに送った内容で始まっている間はプロセスを再利用します。以前の履歴が書き換えられた場合でも、最新の回答が残っている間は再利用し、その回答以降のメッセージだけを送ります。推論レベルが変わった場合や履歴が食い違った場合は、履歴全体で新しい会話を始めます。アイドル状態のプロセスは 15 分後に停止します。

## 再開とクリーンアップ

セッション ID と空でない `StateDir` がそろうと、会話は永続化されます。CLI の会話 ID と送信済み履歴のフィンガープリントが `<StateDir>/<sessionID>/.agy/<slot>.json` に書き込まれます。プログラムの再起動後、次の呼び出しは履歴を再送する代わりに `--conversation <id>` を付けて `agy` を起動します。再開したターンが失敗した場合は、履歴全体で一度だけ新規に始め直します。生きている別のプロセスが所有する状態ファイルは無視されます。`WithCacheTTL` は読まれず、永続化するかどうかは `StateDir` だけで決まります。

会話を閉じると `agy conversations clean --yes <id>` を実行し、続けて `~/.gemini/antigravity-cli/brain/<id>` を削除します。`clean` はこのディレクトリ（thinking のテキストを含むトランスクリプトを保持）を残してしまうためです。会話が閉じられるのは、セッションなしの `Send` の後、新しい会話が古い会話を置き換えるとき、ターンが失敗した後（状態ファイルも削除）、そして `StateDir` なしでアイドルのプロセスが回収されるときです。`StateDir` がある場合、回収はプロセスを停止するだけなので、会話は再開可能なまま残ります。

## 推論と出力の対応付け

推論レベルが目標のエフォートを決め、`agy models` でモデルが公開している中で最も近いエフォート（`-low` ... `-max` で終わる ID はベース ID の下にまとめられます）を `--effort` として送ります。目標以下で最も高い公開エフォートを選び、該当するものがなければ最も低いものを選びます。エフォートのバリアントがないモデルには `--effort` フラグを付けません。

| `Reasoning` | 目標のエフォート |
|---|---|
| `ReasoningMedium` | `medium` |
| `ReasoningHigh` | `high` |
| `ReasoningXHigh` | `xhigh` |
| `ReasoningMax` | `max` |
| その他のレベル | `low` |

CLI の `result` イベントは 1 つの `Output` の choice になり、ステータスが `SUCCESS` 以外の場合は `[Upstream] agy: status <status>: <error>` を返します。使用量は、このターンで状態が `DONE` になったすべての `step_update` イベントの合計です。`input_tokens`、`output_tokens`、`cache_read_tokens` がそれぞれ `Usage.Input`、`Output`、`CacheRead` を埋め、`CacheCreate` は `0` のままです。`result` イベント自体の使用量は会話全体の累計なので使いません。`output_tokens` にはすでに thinking のトークンが含まれています。CLI は thinking のテキストを出力しないため、推論の内容はありません。context がキャンセルされるとプロセスを終了させて `[Canceled] agy: turn: ...` を返します。CLI はテキストしか受け付けないため、画像パートはすべて `[image omitted: agy accepts text input only]` というテキストになります。

## モデルとクォータ

`agy.Models(ctx, config)` はプログラムごとに一度だけ `agy models` を実行し、エフォートの接尾辞を除いたベースのモデル ID を返します。`agy.Usage(ctx, config)` は `agy -p /usage` を実行し、`config.Model` のクォータグループについて 5 時間と週間の残り割合を返します。`gemini` で始まる ID は `Gemini Models` を、それ以外の ID は `Claude and GPT models` を読み取ります。`Model` が空の場合は `[Invalid]` エラーを返します。

## ACP ではなく stream-json を使う理由

`agy` には Agent Client Protocol のサーバー（`agy acp`）も付属していますが、このプロバイダーはあえてヘッドレスの stream-json モードを使っています。

- **一貫性**：`claude-code` と同じ構成（セッションごとに 1 つの stream-json プロセス、共通の `texttool` プロトコル、`Send` のみ）を保つことで、2 つの CLI プロバイダーを 1 つのパターンとして開発・保守できます。Claude Code にはネイティブの ACP がありません。
- **ACP の追加機能を使う場面がない**：ACP の主な追加機能は thinking テキストのストリーミング（`agent_thought_chunk`）ですが、CLI プロバイダーが `SendStream` を公開していない現状では渡す先がありません。ACP への切り替えを再検討する価値があるのは、その状況が変わったときだけです。

## 関連ページ

- [Claude Code のツール呼び出し](/ja/core-concepts-claude-code-tools): 共通のテキストツールプロトコルとネイティブの `search_web` のルール
- [Claude Code CLI](/ja/core-concepts-claude-code): もう 1 つの CLI ベースのプロバイダー
- [セッションキャッシュキー](/ja/core-concepts-sessions): `WithSessionID`
- [残高とクォータ](/ja/configuration-quota): `agy.Usage` によるサブスクリプションの上限
