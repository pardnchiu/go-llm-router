# ストリーミング

回答を正規化されたイベントのストリームとして受け取る方法と、ストリームの失敗がどう報告されるかを説明します。

## 回答をストリーミングする

ストリーミングは型アサーションで取り出すオプション機能です。

```go
streamAgent, ok := agent.(llmrouter.StreamAgent)
if !ok {
	log.Fatalf("%s does not support streaming", agent.Name())
}

events, err := streamAgent.SendStream(ctx, messages, nil, llmrouter.ReasoningHigh, llmrouter.ModeDefault)
if err != nil {
	log.Fatal(err)
}

for evt := range events {
	switch evt.Type {
	case llmrouter.StreamEventText:
		fmt.Print(evt.TextDelta)
	case llmrouter.StreamEventUsage:
		fmt.Printf("\n[usage] in=%d out=%d\n", evt.Usage.Input, evt.Usage.Output)
	case llmrouter.StreamEventError:
		log.Fatal(evt.Err)
	}
}
```

## イベントの種類

Chat Completions と Responses の SSE はどちらも同じイベント型に正規化されるため、呼び出し側が 2 つの上流形式を区別する必要はありません。

```go
const (
	StreamEventText      StreamEventType = "text"
	StreamEventReasoning StreamEventType = "reasoning"
	StreamEventToolCall  StreamEventType = "tool_call"
	StreamEventUsage     StreamEventType = "usage"
	StreamEventDone      StreamEventType = "done"
	StreamEventError     StreamEventType = "error"
)
```

## ツール呼び出しの差分

`tool_call` イベントは `Index` をキーとする `ToolCallDelta` を運びます。あるインデックスの最初のイベントには `ID` と `Name` が含まれ、同じインデックスの後続イベントには `Arguments` の断片だけが含まれるため、`Index` ごとに `Arguments` を連結してください。Gemini は各呼び出しを 1 つのイベントでまとめて送り、`ThoughtSignature` を設定します。Responses のストリームで、引数が差分ではなく最後の `response.output_item.done` アイテムにだけ含まれる場合は、そこで 1 回だけ送出されるため、インデックスごとに連結すれば完全な JSON が得られます。`claude` のリクエストはすべてのツールに `eager_input_streaming` を設定するため、HTML ページ全体のような大きなツール引数も、サーバーがバッファリングした後に一度に届くのではなく、連続した差分として届きます。

## ストリームのエラー

ストリームを開けなかった場合、`SendStream` は `Provider` / `Code` / `Body` を持つ `*llmrouter.StreamError` を返します。200 以外のステータスでは `Code` と `Body` が設定されます。200 の応答でも `Content-Type` が SSE でない場合は `llmrouter.ErrStreamUnsupported` にもアンラップされるため、ステータスコードには `errors.As`、機能の欠如には `errors.Is` がどちらも使えます。`cloudflare` にはストリーミングがなく、`ErrStreamUnsupported` を直接ラップしたエラーを返します。ストリームが開いた後の失敗（監視によるタイムアウト、デコードできないフレーム、上流のエラーフレーム、読み取りエラー）は 1 つの `StreamEventError` イベントとして届き、その後チャネルが閉じます。ストリームのボディにはサイズ上限がなく、エラーに引用されるフレームは 512 バイトに切り詰められます。

## ストリームの監視

すべての SSE レスポンスは、ストリーミング中に監視されます。プローブはストリームが開いてから 30 秒後に実行され、その後は 10 秒ごとに実行されます。3 回連続でプローブが失敗するとストリームを終了します。

| 条件 | エラー |
|---|---|
| バイトがまったく届かない | `[Timeout] <label> stream: no data for 50s` |
| フレームは届いたが、テキスト、推論、ツール呼び出しの内容を含むものがない（例：`ping` イベントのみ） | `[Timeout] <label> stream: data without parsable content for 50s` |
| 直近 16 KiB のテキスト、推論、ツール引数で使われている異なるバイトが 4 種類以下、または最大 4 KiB の断片が繰り返されている（新しいバイトが 512 増えるごとに確認） | `[Timeout] <label> stream: degenerate repetition in last 16384 bytes: "<last 128 bytes>"` |

3 つとも `context.DeadlineExceeded` をラップしているため、呼び出し側は `errors.Is(err, context.DeadlineExceeded)` で他のタイムアウトと同じようにリトライできます。プローブが失敗とみなされるのはパーサーがボディの読み取りで待機している間だけなので、遅いコンシューマーを待っている時間で発動することはありません。また SSE の keep-alive コメント（`:` で始まる行）でもストリームは維持されます。

Gemini は推論中に数分間何も送らないことがあるため、そのストリームは `llmrouter.TimeoutWait` を指定して `llmrouter.SetIdleWindow` を呼び出します。最初のプローブは 10 分後に実行され、無通信が 10 分 20 秒続くとストリームを終了します。それでも切断された接続はより早く検出されます。Gemini のクライアントはフレームのない状態が 30 秒続くと HTTP/2 の ping を送り、20 秒以内に ack が返らなければ接続を切断するためです。

デコードできないフレームはスキップされ、3 回連続すると `[Upstream] <label> stream decode: 3 consecutive frames` でストリームを終了します。

## 関連ページ

- [ストリームのシンボル](/ja/api-reference-streaming): `StreamEvent` のフィールドと SSE ヘルパー
- [タイムアウトと上限](/ja/configuration-limits): 読み取り上限
