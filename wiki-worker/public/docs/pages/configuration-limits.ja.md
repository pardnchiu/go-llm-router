# タイムアウトと上限

このライブラリが適用するリクエストのタイムアウトと、レスポンスの読み取り上限です。

## 値

| 項目 | 値 | 定義元 |
|---|---|---|
| リクエストのタイムアウト | 15 分 | `llmrouter.TimeoutHTTPLong`。`NewHTTPClient` / `NewStreamHTTPClient` 経由 |
| レスポンスヘッダーのタイムアウト | 15 秒 | `llmrouter.TimeoutHTTPShort`。`NewStreamHTTPClient` 経由（`codex`、`grok` / `xai`、Codex / Grok の OAuth リクエスト） |
| モデル一覧 / 使用量照会のタイムアウト | 15 秒 | HTTP ベースの各 `Models` / `Usage` 内の `llmrouter.TimeoutHTTPShort`。`claudecode` と `agy` は独自のタイムアウトなしで CLI を実行します |
| ストリームのアイドル / 繰り返しの監視 | プローブが 3 回連続で失敗すると終了。最初は 30 秒後、以降は 10 秒ごと（合計 50 秒）。Gemini の最初のプローブは 10 分後 | `llmrouter.WatchIdle` / `SetIdleWindow`。[ストリーミング](/ja/core-concepts-streaming#ストリームの監視) を参照 |
| デバイスコードログインの待機 | 最大 10 分。サーバーが間隔を指定しない限り 5 秒ごとにポーリング | `llmrouter.TimeoutWait` / `IntervalBackoff`。[OAuth トークン](/ja/configuration-oauth#ローカルのブラウザーなしでログインする) を参照 |
| Gemini の音声向け要約 | 5 分 | `summary.VoiceReply` |
| ストリーミングでない音声ボディの上限 | 64 MiB。SSE ストリームには上限なし | `llmrouter.StreamBodyLimit` |
| エラーボディの上限 | 8 KiB | `llmrouter.ErrorBodyLimit` |

## 関連ページ

- [ストリームのシンボル](/ja/api-reference-streaming): すべての読み取り上限の定数
