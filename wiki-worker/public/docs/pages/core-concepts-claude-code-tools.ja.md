# Claude Code のツール呼び出し

`claude-code@` と `agy@` が `toolDefs` をテキストプロトコルに変換し、CLI の返答からツール呼び出しをパースし直す仕組みを説明します。どちらの CLI もあなたのツールをネイティブに公開しないためです。両者は共通の `core/oauth/binary/texttool` パッケージを使います。

## モデルに見える内容

各プロバイダーは `texttool` からプロンプトを組み立てます。`prompts/base.md`（`<system_prompt>` ブロックに従い、プレーンテキストで返答する）にはプロバイダーが自分のネイティブツールの行で埋める `{.DEFAULT_TOOL}` プレースホルダーがあり、ツールがある場合は `prompts/protocol.md` が加わります。`claude-code` は "You have no native tools." を埋めてプロンプトを `--system-prompt` として渡し、`agy` は `search_web` のルールを埋めて、生成する agent ファイルにプロンプトを書き込みます。

`toolDefs` が空でない場合、プロセスはツール用のプロンプトで起動し、最初のターンに `<tools>` ブロックが含まれます。

```text
<tools>
names: read_file, search_web, find_tools
find_tools: {"name":"find_tools","description":"...","parameters":{...}}
</tools>
```

一覧に載るのはツール名だけです。唯一の例外は `find_tools` という名前のツールで、その完全な定義が含まれます。プロンプトはモデルに対し、他のツールを呼ぶ前に `{"query": "select:NAME[,NAME]"}`（またはキーワード）で `find_tools` を呼び出してスキーマを取得するよう指示します。ツールを数個より多く渡す場合は、要求されたスキーマを返す `find_tools` ツールを宣言してください。ターン間でツールの一覧が変わると、新しい `<tools>` ブロックが送られて古いものを置き換えます。

特定のツールを `find_tools` を経由せずに使えるようにするには、`llmrouter.WithPreloadTools` で名前を指定します。それらの完全な定義が `find_tools` と並べて埋め込まれます：

```go
ctx = llmrouter.WithPreloadTools(ctx, []string{"read_file", "run_command"})
```

`toolDefs` にない名前は無視され、空のリストでは `ctx` は変わりません。

以降のターンは `<user>`、`<assistant>`、`<system>`、`<tool_result name="...">` ブロックとして届き、以前の assistant のツール呼び出しは `<tool_call>` 行として再生されます。`texttool.WriteInitial` と `texttool.WriteMessages` はこれらのブロックを `Writer` インターフェース（`WriteText`、`WriteImage`）を通して書き出すため、画像の送り方は各プロバイダーが決めます。`claude-code` は画像ブロックとして転送し、`agy` はテキストに置き換えます。

プロトコルのプロンプトはモデルに対し、返答内のすべてのブロックは書かれたとおりに実行されることも伝えます。同じ返答の後続テキストで呼び出しを取り消したり訂正したりはできないため、誤りはその `<tool_result>` が届いてから直します。コードフェンスやバッククォート内のブロックはテキストとして表示され、実行されません。

## agy のネイティブ search_web

`agy` はネイティブツールを 1 つだけ残しています。`search_web` です。プロンプトはモデルに対し、`search_web` は `<tool_call>` ブロックの中ではなくネイティブに呼び出し、すべての Web 検索にこれを使うよう指示します。`<tools>` に載っている Web 検索ツールやシステムプロンプトで名前が挙がっている Web 検索ツールはこれで置き換えられ、`<tool_call>` 経由で呼ばれることはありません。返答に `<tool_call>` ブロックも必要な場合は、検索が先に実行されます。`search_web` の呼び出しがあなたに見えることはなく、返ってくるのは最終的なテキストとあなた自身のツール呼び出しだけです。

## 受け付ける呼び出し形式

モデルには次の形式で答えるよう指示します。

```text
<tool_call name="read_file">{"path": "README.md"}</tool_call>
```

パーサーは、モデルが自発的に出力する形式も受け付けます。

| 形式 | 引数 |
|---|---|
| `<tool_call name="X">{json}</tool_call>` | JSON ボディをそのまま使用（JSON 文字列内の未エスケープな制御文字 `< 0x20` は直前に `\` がない限り自動で `\uXXXX` にエスケープされます）。閉じタグを含むボディでも全体を読み取ります。JSON ボディが完結し、その直後が返答の終わりか次の開始タグであれば `</tool_call>` は省略できます |
| `<parameter name="k">v</parameter>` を子に持つ `<invoke name="X">` | JSON オブジェクトとして組み立て直します。各値は可能なら JSON としてデコードし、そうでなければ文字列のまま保持します |
| パラメーター付きの `<invoke_tool name="X">` | `invoke` と同じ |
| `name` と `arguments` のパラメーターを持つ `<invoke_tool>` | それらのパラメーターから名前と引数を読み取ります |

名前空間の接頭辞が付いたタグ（`<ns:invoke>`）や `</parameter_name>` の閉じタグも受け付けます。開始タグは `name=` の前に任意の空白（改行を含む）を許容し、名前の後ろに任意の空白と `>` の代わりに `:` を置く形（例：`<tool_call name="X":{json}`）も受け付けます。これらのタグはどれも、JSON ボディと `<parameter>` の子要素のどちらでも持てます。

## 呼び出しとみなさないもの

| ケース | 結果 |
|---|---|
| フェンスで囲まれたコードブロックやインラインコード内のタグ | テキストとして保持 |
| `<tool_call name="x">{}</tool_call>` | 破棄（プレースホルダーであり、呼び出しではない） |
| 名前が空の呼び出し | 破棄 |
| 空のボディ | 引数は `{}` になる |
| 閉じタグのないタグ（完結した JSON ボディの直後が返答の終わりか次の開始タグである場合を除く） | そのタグ以降のテキストをすべてテキストとして保持 |

## 結果の Output

`texttool.ParseReply` は返答を `Output` のメッセージに変換します。パースされた各呼び出しは `Type: "function"` と ID `call_` + 16 進 24 文字を持つ `ToolCall` になり、`FinishReason` は `tool_calls` になります。呼び出しブロックの外にあるテキストは `Content` に残ります。

少なくとも 1 つの呼び出しがパースされた場合、残ったテキストは調整されます。プロトコルのタグ（取り残された `</tool_call>`、フェンス内や自己終了形の呼び出しブロック）がまだ含まれていれば `Content` は空になり、空のタグの組だけなら `Processing` に設定されます。テキストも呼び出しもない返答は `texttool.ErrEmptyReply` を返し、`claude: [Upstream] reply: neither an answer nor tool calls`（または `agy: ...`）としてラップされます。

## 関連ページ

- [Claude Code CLI](/ja/core-concepts-claude-code): 要件とプロセスのライフサイクル
- [Antigravity CLI](/ja/core-concepts-agy): `agy` の要件とプロセスのライフサイクル
- [ツール呼び出し](/ja/core-concepts-tool-calls): 共通のツールと結果の形式
