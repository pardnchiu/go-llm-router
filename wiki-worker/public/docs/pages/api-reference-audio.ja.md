# 音声の型

STT と TTS のオプションと結果、プロバイダーごとのエンドポイント、PCM ヘルパーです。

## オプションと結果

```go
type STTOptions struct{ Prompt, Language, MimeType string }
type STTResult struct{ Text string }
type TTSOptions struct{ Voice, Format string } // wav（デフォルト）/ mp3 / opus / aac / flac / pcm
type TTSResult struct{ Audio []byte; MimeType string }
```

## プロバイダーごとのエンドポイント

| プロバイダー | STT エンドポイント | TTS エンドポイント | TTS の結果 |
|---|---|---|---|
| `openai` | `/v1/audio/transcriptions` | `/v1/audio/speech` | 指定した `Format`。デフォルトは `wav` |
| `gemini` | `:generateContent` による逐語的な文字起こし | `:generateContent` の `AUDIO` モダリティ | WAV |
| `openrouter` | `/api/v1/audio/transcriptions`（multipart） | `/api/v1/audio/speech` | `Format` が `mp3` なら MP3、それ以外は WAV |

## PCM ヘルパー

| 関数 | シグネチャ |
|---|---|
| `PCMRate` | `func(mime string) int`。判定できない場合は `24000` |
| `WrapPCM16` | `func(pcm []byte, rate int) ([]byte, error)`。44 バイトの WAV ヘッダーを先頭に付加し、レートが正でないかヘッダーを超える場合は `[Invalid]`、PCM が WAV のサイズフィールドを超える場合は `[Limit]` を返す |

## 関連ページ

- [音声出力](/ja/core-concepts-speech)：デフォルトの音声とフォーマットの扱い
