# モデルフィルター

プロバイダーのモデルを一覧し、テキスト、音声合成、文字起こし、画像、判定の各モデルに絞り込む方法を説明します。

## モデルの一覧取得

```go
ids, err := openai.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{TextOnly: true})
```

## フラグのルール

`ModelFilter` の 4 つのマーカーフラグは積集合として働きます。マーカーベースのプロバイダーは、モデル ID に次のルールを適用します。

| フラグ | ルール |
|---|---|
| `TextOnly` | 画像、音声、動画、埋め込みなど、チャット以外のモデルを除外 |
| `STTOnly` | `transcribe`、`whisper-` マーカーを残す |
| `TTSOnly` | `-tts`、`tts-` マーカーを残す |
| `ImageOnly` | `-image`、`image-`、`imagen-`、`imagine-`、`nano-banana` マーカーを残し、`-video`、`video-`、`veo-`、`sora-` を**除外** |

`STTOnly`、`TTSOnly`、`ImageOnly` は、`-live` を含む ID も除外します。これらのモデルは通常の HTTP では提供されないためです。

`DecisionOnly` には ID マーカーがありません。判定モデルはベンダーのカタログからしか識別できないため、効果があるのは `openrouter` だけです。

`ImageOnly` が動画を除外するのは意図的です。`grok-imagine-video` も `imagine-` マーカーに一致するため、除外しないと画像モデルの選択肢に、`GenerateImage` で使えないモデルとして表示されてしまいます。

## プロバイダーごとの対応

フラグの対応状況はプロバイダーごとに異なります。対応していないフラグはエラーにせず無視します。

| プロバイダー | `TextOnly` | `STTOnly` | `TTSOnly` | `ImageOnly` | `DecisionOnly` | 判定の根拠 |
|---|---|---|---|---|---|---|
| `openai`, `gemini`, `xai`, `grok` | ✓ | ✓ | ✓ | ✓ | — | 上記のモデル ID マーカー |
| `openrouter` | ✓ | ✓ | ✓ | ✓ | ✓ | ベンダーのカタログ。1 回の呼び出しで 1 つ（`ImageOnly` > `TTSOnly` > `STTOnly` > `DecisionOnly`）：`/api/v1/images/models`、`/api/v1/models?output_modalities=speech` / `transcription` / `decisions`。`TextOnly` は上記のマーカーを追加で適用 |
| `cloudflare` | ✓ | ✓ | ✓ | — | — | Workers AI のタスク名（`STTOnly` > `TTSOnly`。デフォルトは `Text Generation`） |
| `claude`, `copilot`, `deepseek`, `mistral`, `nvidia`, `ollama-cloud`, `codex` | ✓ | — | — | — | — | 上記のモデル ID マーカー |
| `claude-code` | — | — | — | — | — | `claudecode.Models(ctx, config)` はフィルターを受け取らず、CLI の `initialize` レスポンスから解決済みのモデル ID を返します |
| `agy` | — | — | — | — | — | `agy.Models(ctx, config)` はフィルターを受け取らず、`agy models` からエフォートの接尾辞を除いたベースのモデル ID を返します |
| `typesafe` | — | — | — | — | — | `typesafe.Models(ctx, config)` はフィルターを受け取りません。一覧に含まれるモデルはすべて判定モデルです |

## 関連ページ

- [モデルフィルターのシンボル](/ja/api-reference-model-filters): `ModelFilter`、`ModelInfo`、分類関数
- [判定質問](/ja/core-concepts-decisions): `DecisionOnly` による判定モデルの一覧取得
