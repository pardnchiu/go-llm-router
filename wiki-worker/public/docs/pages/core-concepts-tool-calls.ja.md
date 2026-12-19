# ツール呼び出し

すべてのプロバイダーで共通の方法でツールを宣言し、ツールの結果を返す方法を説明します。

## ツールの宣言

ツール定義は OpenAI の形式を使います。`Parameters` は `json.RawMessage` なので、JSON Schema をそのまま渡せます。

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

## 結果の返却

結果は `Role: "tool"` と `ToolCallID` で返します。`ToolCallID` には assistant ターンの `ToolCall.ID` を変更せずにそのまま渡します。Gemini には独自の呼び出し ID がないため、アダプターは `ToolCall.ID` に関数名を設定し、`ToolCallID` を `functionResponse` の name として送り返します。さらに Gemini は `ToolCall.ThoughtSignature` を付けてきます。これは**そのまま送り返す必要があり**、そうしないと次のターンが拒否されます。Gemini は各呼び出しの引数を `Arguments` から組み立て直します。`Arguments` またはツールの `Parameters` が不正な JSON の場合、`Send` / `SendStream` はリクエストを送る前に `[Invalid] gemini: tool call ... arguments` / `tool ... parameters` を返し、空の値はそのまま通します。

## サーバー側のツール：X 検索

`x_search` は xAI 側で実行されるツールです。1 回のリクエストの中で、Grok はキーワードや意味で X を検索し、ユーザーを調べ、スレッド全体を読んでから、見つけた内容をもとに回答します。あなたのコードがこれを実行することはなく、そのツール呼び出しを目にすることもありません。

| 項目 | 動作 |
|---|---|
| プロバイダー | `xai`（API キー）と `grok`（OAuth） |
| モデル | すべての `grok-*` チャットモデル。`imagine` の画像・動画モデルは除外（`grok.SupportsXSearch`） |
| 付与される条件 | リクエストが少なくとも 1 つの関数ツールを宣言している場合のみ。ツールのないリクエストには付与しません |
| 受け取るもの | 最終的な回答テキストと、あなた自身の関数呼び出し。検索の各ステップは `custom_tool_call` アイテムとして届き、`Send` と `SendStream` の両方が破棄します |
| コスト | xAI は検索ごとにトークンとは別に課金し、1 つの質問で多数の検索が発生することがあります。あるテスト質問では、モデルによって 3 回から 27 回の検索が行われました |
| 無効化 | まだオプションはありません。ツールなしでリクエストを送るか、Grok 以外のプロバイダーを使ってください |

```go
agent, _ := router.New(router.Config{
	Name:   "xai@grok-4.3",
	APIKey: os.Getenv("XAI_API_KEY"),
})
out, _, _ := agent.Send(ctx, []llmrouter.Message{
	{Role: "user", Content: "What did @xai post this week?"},
}, tools, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
```

`tools` は上の `get_weather` の例のような、空でない関数ツールのリストであれば何でもかまいません。それが存在することで `x_search` が付与されます。

## ネイティブツール：agy の search_web

`search_web` は `agy` CLI のネイティブツールです。`toolDefs` の有無にかかわらず、すべての `agy@` エージェントが呼び出せます。CLI の中で実行されるため、あなたのコードが実行することも、その呼び出しを受け取ることもありません。

| 項目 | 動作 |
|---|---|
| プロバイダー | `agy` のみ |
| 使える条件 | 常に使える。ツールなしとツールありのどちらのエージェントも `search_web` を宣言 |
| 使われる場面 | すべての Web 検索、および `toolDefs` のどのツールも提供しない最新情報や外部情報が必要な回答 |
| 独自の検索ツール | `toolDefs` にある、またはシステムプロンプトで名指しされた Web 検索ツールは `search_web` に置き換えられ、`ToolCall` として返されない |
| 順序 | 同じ応答であなたのツールも呼ぶ場合、検索を先に終える |
| 受け取るもの | 最終的なテキストとあなた自身のツール呼び出し。`search_web` のステップは返されない |
| 無効化 | 方法はない。`agy` 以外のプロバイダーを使う |

## CLI プロバイダー

`claude-code` と `agy` は同じ `Tool` 定義を受け取り、同じ `ToolCall` 形式を返しますが、CLI はそれらをネイティブのツールとしては扱いません。ツールはテキストプロトコルに変換され、返答からパースし直されます。[Claude Code のツール呼び出し](/ja/core-concepts-claude-code-tools) を参照してください。

## 関連ページ

- [メッセージ型](/ja/api-reference-messages): `Tool`、`ToolCall`、`ToolCallFunction` のフィールド
- [ストリーミング](/ja/core-concepts-streaming): `tool_call` イベントとして届くツール呼び出し
