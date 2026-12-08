# モデルフィルターのシンボル

`Models` の絞り込みを支える型と分類関数です。

## シンボル

| シンボル | シグネチャ |
|---|---|
| `ModelFilter` | `struct{ TextOnly, STTOnly, TTSOnly, ImageOnly, DecisionOnly bool }` |
| `ModelInfo` | `struct{ ID string; Thinking bool; Efforts, Endpoints []string }` |
| `IsTextModel` / `IsSTTModel` / `IsTTSModel` / `IsImageModel` | `func(id string) bool` |
| `MatchModelFilter` | `func(id string, filter ModelFilter) bool`。4 つのマーカーフラグを確認し、`DecisionOnly` は無視します |

## 一覧レスポンスの型

`Models` が絞り込みの前にデコードするレスポンスの形式です。

| 型 | 使用するプロバイダー | フィールド |
|---|---|---|
| `Models` | `claude`、`openai`、`xai`、`grok`、`deepseek`、`nvidia`、`ollama-cloud`、`openrouter` | `Data[].ID` |
| `CopilotModels` | `copilot` | `Data[]`: `ID`、`ModelPickerEnabled`、`SupportedEndpoints`、`Capabilities.Type`、`Capabilities.Supports.ReasoningEffort`、`Policy.State` |
| `MistralModels` | `mistral` | `Data[]`: `ID`、`Capabilities.CompletionChat`、`Capabilities.Reasoning` |
| `GeminiModels` | `gemini` | `Models[]`: `Name`、`SupportedGenerationMethods`、`Thinking` |
| `CloudFlareModels` | `cloudflare` | `Result[]`: `Name`、`Task.Name` |

## 関連ページ

- [モデルフィルター](/ja/core-concepts-model-filters): フラグのルールとプロバイダーごとの対応
