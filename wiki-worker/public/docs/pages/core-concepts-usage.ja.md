# 使用量の正規化

ベンダーごとに異なるトークンカウンターを、1 つの `Usage` 形式にまとめる方法を説明します。

## Usage の形式

トークンのフィールド名はベンダーごとに異なります。OpenAI 系は `prompt_tokens` / `completion_tokens`、Anthropic は `input_tokens` / `output_tokens` を使い、キャッシュ関連のフィールドはさらにばらばらです。`Usage.UnmarshalJSON` はこれらを 1 つの形式にまとめます。

```go
type Usage struct {
	Input       int
	Output      int
	CacheCreate int
	CacheRead   int
}
```

## キャッシュの計上

`prompt_tokens_details.cached_tokens` は `Input` から差し引かれて `CacheRead` に加算されるため、キャッシュヒットが二重に計上されることはありません。Responses API のアダプター（`input_tokens_details.cached_tokens`）と Gemini（`cachedContentTokenCount`）も同じ差し引きを行います。

## CLI プロバイダー

CLI ベースのプロバイダーは、HTTP ボディではなく CLI の stream-JSON 出力から使用量を読み取ります。`claude-code` は `result` 行の `input_tokens`、`output_tokens`、`cache_read_input_tokens`、`cache_creation_input_tokens` を 4 つのフィールドすべてに対応させます。`agy` の `result` の使用量は会話全体の累計であるため、そのターンで状態が `DONE` になった各 `step_update` イベントのステップごとの使用量を合算します。`Input`、`Output`（thinking を含む）、`CacheRead` を埋め、`CacheCreate` は `0` のままです。

## 推論トークン

Gemini は thinking トークンを `thoughtsTokenCount` として別に報告します。`Send` と `SendStream` のどちらでも、`candidatesTokenCount` と合わせて `Output` に加算されます。

## 関連ページ

- [残高とクォータ](/ja/configuration-quota): アカウント単位の残りクレジット
- [メッセージ型](/ja/api-reference-messages): `Output` の中での `Usage` の位置
