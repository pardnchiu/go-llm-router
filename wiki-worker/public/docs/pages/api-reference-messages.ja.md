# メッセージ型

リクエストメッセージ、ツール、レスポンス出力の各型のフィールドです。

## 型

| 型 | フィールド |
|---|---|
| `Message` | `Role`、`Content`（`string` または `[]ContentPart`）、`ReasoningContent`、`ToolCalls`、`ToolCallID` |
| `ContentPart` | `Type`（`text` / `image_url`）、`Text`、`ImageURL` |
| `ImageURL` | `URL`（data URI も可）、`Detail` |
| `Tool` / `ToolFunction` | `Type`、`Function{Name, Description, Parameters json.RawMessage}` |
| `ToolCall` | `ID`、`Type`、`Function`（`ToolCallFunction{Name, Arguments}`）、`ThoughtSignature` |
| `Output` | `Choices`、`Usage`、`ServiceTier`、`Error` |
| `OutputChoices` | `Message`、`Delta`、`FinishReason` |
| `Usage` | `Input`、`Output`、`CacheCreate`、`CacheRead`。独自の `UnmarshalJSON` を持ちます |

## 関連ページ

- [ツール呼び出し](/ja/core-concepts-tool-calls)
- [使用量の正規化](/ja/core-concepts-usage)
