# 画像の型

画像のオプション、結果、プロバイダーごとのエンドポイント、画像用のヘルパーです。

## オプションと結果

```go
type ImageOptions struct {
	AspectRatio string // "1:1" "16:9" "4:3"
	Size        string // "1k" "2k" "4k"
	Quality     string // "low" "medium" "high"
	RefImageB64 string
	RefMime     string
}

type ImageResult struct {
	B64      string
	MimeType string
	Revised  string
}
```

## プロバイダーごとのエンドポイント

| プロバイダー | エンドポイント | 結果 |
|---|---|---|
| `openai` | `/v1/images/generations`、参照画像があれば `/v1/images/edits` | PNG（`output_format`）、`Revised` を設定 |
| `codex` | ChatGPT Codex Responses の `image_generation` ツール | 結果イベントの `output_format`。なければ PNG。`Revised` を設定 |
| `gemini` | `:generateContent` | レスポンスの `inlineData.mimeType` |
| `xai` / `grok` | `/v1/images/generations`、参照画像があれば `/v1/images/edits` | レスポンスの `mime_type`。なければ JPEG |
| `openrouter` | `/api/v1/images` | レスポンスの `media_type`。なければ PNG |

## ヘルパー

| 関数 | シグネチャ |
|---|---|
| `ImagePixelSize` | `func(opts ImageOptions) string`。`Size` は短辺に適用されます |
| `DataURI` | `func(mime, b64 string) string` |

## 関連ページ

- [画像生成](/ja/core-concepts-images)
