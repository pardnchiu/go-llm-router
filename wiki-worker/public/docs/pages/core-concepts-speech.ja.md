# 音声出力

各 TTS プロバイダーがデフォルトの音声をどう選び、どの音声フォーマットを返せるかを説明します。

## 音声とフォーマット

音声モデルはチャットモデルと同じ方法で選択します。出力は各アップストリームがエンコードできる形式に依存します。

| プロバイダー | デフォルトの音声 | `TTSOptions.Format` |
|---|---|---|
| `openai` | `alloy` | そのまま転送。空の場合は `wav` |
| `gemini` | `Kore` | 無視され、常に PCM から生成した WAV |
| `openrouter` | OpenRouter カタログにおけるそのモデルの `supported_voices` の先頭エントリ | `mp3` はそのまま通過。それ以外の値はすべて PCM を要求して WAV を返します |

## OpenRouter の音声検証

OpenRouter の音声はモデルごとに異なり、共通のデフォルトがありません。そのため、サポートされていない音声はアップストリームの不透明な `Provider returned 400` ではなく、そのモデルで有効な音声の一覧とともにローカルでエラーになります。

## 関連ページ

- [音声の型](/ja/api-reference-audio)：STT と TTS のオプション、エンドポイント、PCM ヘルパー
- [モデルフィルター](/ja/core-concepts-model-filters)：`TTSOnly` / `STTOnly` による音声モデルの一覧取得
