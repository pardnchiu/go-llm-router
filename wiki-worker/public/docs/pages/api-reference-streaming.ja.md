# ストリームのシンボル

ストリームのイベント型、ストリームのエラー、SSE ヘルパー、読み取り上限の定数です。

## シンボル

| シンボル | シグネチャ / 内容 |
|---|---|
| `StreamEvent` | `Type`、`TextDelta`、`ReasoningDelta`、`ToolCall`、`Usage`、`FinishReason`、`Err` |
| `StreamEventType` | `text` / `reasoning` / `tool_call` / `usage` / `done` / `error` |
| `ToolCallDelta` | `Index`、`ID`、`Name`、`Arguments`、`ThoughtSignature` |
| `StreamError` | `Provider`、`Code`、`Body`、`Err`。`Error()` と `Unwrap()` を実装 |
| `ErrStreamUnsupported` | `error` |
| `OpenStream` | `func(ctx, client *http.Client, url string, headers map[string]string, body map[string]any, label string) (*http.Response, error)` |
| `StreamChat` / `StreamResponses` | `func(resp *http.Response, label string) <-chan StreamEvent` |
| `ResponsesStreamError` | `func(label, data string) error` |
| `ScanSSE` | `func(reader *bufio.Reader, handle func(event, data string) bool) error` |
| `TruncateFrame` | `func(data string) string` |
| `WatchIdle` | `func(body io.ReadCloser, label string) io.ReadCloser`。SSE ボディをアイドルと繰り返しの監視（watchdog）で包みます。`OpenStream`、`grok` / `xai`、`codex` が適用します |
| `SetIdleWindow` | `func(body io.Reader, probe time.Duration)`。監視対象のボディで最初のプローブまでの遅延を置き換え、タイマーをリセットします。監視されていないボディ、閉じたボディ、`probe <= 0` では何もしません。Gemini は `TimeoutWait` を設定します |
| `TouchIdle` | `func(body io.Reader, deltas ...string)`。パーサーは内容を含むフレームごとにこれを呼び出し、テキスト、推論、ツール引数の差分を繰り返し検出に渡します。監視されていないボディでは何もしません |
| `DecodeFrame` | `func(body io.Reader, label, data string, v any) (bool, error)`。1 フレームをアンマーシャルします。デコードできないフレームは `false, nil` を返してスキップし、3 回連続すると `[Upstream]` エラーを返します。監視されていないボディでは最初の失敗でエラーになります |
| 監視のタイミング | `StreamProbeInterval` 30 s、`StreamRecheckInterval` 10 s、`StreamMaxProbeFailures` 3 |
| 繰り返し検出 | `StreamRepeatWindow` 16 KiB、`StreamRepeatMaxPeriod` 4 KiB、`StreamRepeatMaxBytes` 4、`StreamRepeatCheckBytes` 512 |
| 読み取り上限 | `StreamBodyLimit` 64 MiB、`ErrorBodyLimit` 8 KiB、`ErrorFrameLimit` 512 B、`JSONBodyLimit` 64 KiB。SSE ストリームには上限がなく、`StreamBodyLimit` はストリーミングでない音声のダウンロードを制限します |

## 関連ページ

- [ストリーミング](/ja/core-concepts-streaming): イベントの受信とストリームエラーの処理
