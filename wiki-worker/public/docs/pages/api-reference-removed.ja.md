# 削除された API

すでに存在しないエクスポート済みシンボルと、それを削除したリリース、代わりに使うものをまとめています。

## v1.0.0

v1.0.0 では、プロバイダーパッケージを認証方式ごとに再編成し、3 つの Grok パッケージを `core/grok` に統合し、Grok のプロバイダー名を入れ替えました（`grok@` は OAuth サブスクリプション、`xai@` は API キーになりました。`grok-oauth@` は認識されなくなり、ルーターの compat フォールバックに流れます）。以下で移動したパッケージは、行に別途記載がない限り、新しいパスで同じエクスポートを保持しています。

| シンボル | パッケージ | 状態 | 最後に存在したバージョン | 代替 |
|---|---|---|---|---|
| `PROVIDER_GROK_OAUTH` | `core` | Removed in v1.0.0 | v0.10.5 | `llmrouter.PROVIDER_GROK`（`grok`、OAuth）。API キーのプロバイダーは `llmrouter.PROVIDER_XAI`（`xai`）になりました |
| `Config.EnableClaude` | `core`、`core/router` | Removed in v1.0.0（名前変更） | v0.10.5 | `Config.EnableBinary`。`claude-code@` と `agy@` の両方で必要です |
| `New`、`Models`、`Usage`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/grokOauth`（パッケージ `grokoauth`） | Removed in v1.0.0 | v0.10.5 | `core/grok` の `Token` を渡した `grok.New`、`grok.Models`、`grok.Usage` |
| `RequestImage` | `core/grok` | Removed in v1.0.0 | v0.10.5 | `(*grok.Agent).GenerateImage` |
| `ResponsesAPI`、`BuildBody`、`ParseSSEStream` | `core/xai` | Removed in v1.0.0 | v0.10.5 | 公開された代替なし。`core/grok` の内部実装 |
| `SupportsXSearch` | `core/xai` | Removed in v1.0.0（移動） | v0.10.5 | `grok.SupportsXSearch` |
| `Content`、`Output`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/claude` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/claude` の同じシンボル |
| `ImageInput`、`ReadImageStream`、`Agent.Name`、`Agent.Send`、`Agent.SendStream`、`Agent.Speak`、`Agent.Transcribe` | `core/openai` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/openai` の同じシンボル |
| `Content`、`FunctionCall`、`FunctionResponse`、`InlineData`、`ModelInfos`、`Output`、`Part`、`Agent.Name`、`Agent.Send`、`Agent.SendStream`、`Agent.Speak`、`Agent.Transcribe` | `core/gemini` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/gemini` の同じシンボル |
| `VoiceReply` | `core/gemini/summary` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/gemini/summary` の同じシンボル |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/deepseek` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/deepseek` の同じシンボル |
| `ModelInfos`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/mistral` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/mistral` の同じシンボル |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/nvidia` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/nvidia` の同じシンボル |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/cloudflare` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/cloudflare` の同じシンボル |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/compat` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/compat` の同じシンボル |
| `Agent.Decide`、`Agent.Name` | `core/typesafe` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/typesafe` の同じシンボル |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/ollamaCloud` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/ollamacloud` の同じシンボル |
| `Agent.Decide`、`Agent.Name`、`Agent.Send`、`Agent.SendStream`、`Agent.Speak`、`Agent.Transcribe` | `core/openRouter` | Removed in v1.0.0（移動） | v0.10.5 | `core/api_key/openrouter` の同じシンボル |
| `CheckBinary`、`Is`、`Agent.Name`、`Agent.Send`、`limitedBuffer.String`、`limitedBuffer.Write` | `core/claudeCode`（パッケージ `claudeCode`） | Removed in v1.0.0（移動） | v0.10.5 | `core/oauth/binary/claudecode`（パッケージ `claudecode`）の同じシンボル。テキスト版ツール呼び出しプロトコルは `core/oauth/binary/texttool` にあります |
| `Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/openaiCodex`（パッケージ `openaicodex`） | Removed in v1.0.0（移動） | v0.10.5 | `core/oauth/codex`（パッケージ `codex`）の同じシンボル |
| `ModelInfos`、`Agent.Name`、`Agent.Send`、`Agent.SendStream` | `core/copilot` | Removed in v1.0.0（移動） | v0.10.5 | `core/oauth/copilot` の同じシンボル |
| `ConvertInput`、`ConvertOutput`、`ConvertTools`、`Output`、`ToolCall` | `core/copilot/response`（パッケージ `copilotResponse`） | Removed in v1.0.0（移動） | v0.10.5 | `core/oauth/copilot/response`（パッケージ `response`、alias `oauthcopilotresponse`）の同じシンボル |
| `ClearToken`、`DeviceCode`、`EnsureFresh`、`HasToken`、`Load`、`Login`、`LoginWithCallback`、`LoginWithDeviceCode` | `core/oauth/codex`（パッケージ `oauthCodex`） | Removed in v1.0.0（移動） | v0.10.5 | `core/oauth/login/codex`（パッケージ `codex`、alias `oauthlogincodex`）の同じシンボル |
| `ClearToken`、`DeviceCode`、`EnsureFreshSession`、`GopilotAccessToken`、`HasToken`、`Load`、`LoginWithCallback` | `core/oauth/copilot`（パッケージ `oauthCopilot`） | Removed in v1.0.0（移動） | v0.10.5 | `core/oauth/login/copilot`（パッケージ `copilot`、alias `oauthlogincopilot`）の同じシンボル |
| `ClearToken`、`EnsureFresh`、`HasToken`、`Load`、`LoginWithCallback`、`Submit` | `core/oauth/grok`（パッケージ `oauthGrok`） | Removed in v1.0.0（移動） | v0.10.5 | `core/oauth/login/grok`（パッケージ `grok`、alias `oauthlogingrok`）の同じシンボル |

## v0.9.3

| シンボル | パッケージ | 状態 | 最後に存在したバージョン | 代替 |
|---|---|---|---|---|
| `Usage` | `core/ollamaCloud` | Removed in v0.9.3 | v0.9.2 | 公開された代替なし。Ollama Cloud は 2026-08-31 の料金改定以降、上限ではなく利用額を報告するため |

## v0.9.0

v0.9.0 ではプロバイダー名を `core` の共有定数に移しました。`Name()` の出力は変わりません。

| シンボル | パッケージ | 状態 | 最後に存在したバージョン | 代替 |
|---|---|---|---|---|
| `Prefix` | `core/claude` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLAUDE + "@"` |
| `Prefix` | `core/cloudflare` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CLOUDFLARE + "@"` |
| `Prefix` | `core/copilot` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_COPILOT + "@"` |
| `Prefix` | `core/deepseek` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_DEEPSEEK + "@"` |
| `Prefix` | `core/gemini` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GEMINI + "@"` |
| `Prefix` | `core/grok` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK + "@"` |
| `Prefix` | `core/grokOauth` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_GROK_OAUTH + "@"` |
| `Prefix` | `core/mistral` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_MISTRAL + "@"` |
| `Prefix` | `core/nvidia` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_NVIDIA + "@"` |
| `Prefix` | `core/ollamaCloud` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OLLAMA_CLOUD + "@"` |
| `Prefix` | `core/openRouter` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENROUTER + "@"` |
| `Prefix` | `core/openai` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_OPENAI + "@"` |
| `Prefix` | `core/openaiCodex` | Removed in v0.9.0 | v0.8.4 | `llmrouter.PROVIDER_CODEX + "@"` |

## v0.5.3

| シンボル | パッケージ | 状態 | 最後に存在したバージョン | 代替 |
|---|---|---|---|---|
| `ImageOptions` | `core/openaiCodex` | Removed in v0.5.3 | v0.5.2 | `ImageAgent.GenerateImage` を通じた `llmrouter.ImageOptions`。すべての画像プロバイダーで共通です |

## v0.3.0

v0.3.0 では文字列の推論レベルを型付きの `llmrouter.Reasoning` に置き換え、それに伴い文字列用のヘルパーを削除しました。

| シンボル | パッケージ | 状態 | 最後に存在したバージョン | 代替 |
|---|---|---|---|---|
| `ReasoningDisabled` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningNone` と比較 |
| `ClampReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ClampReasoning` |
| `FloorReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ClampReasoning` |
| `MinReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits`（下限） |
| `MaxReasoningLevel` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent.ReasoningLimits`（上限） |
| `SupportReasoningEffort` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent` の型アサーション |
| `SupportsReasoningSwitch` | `core` | Removed in v0.3.0 | v0.2.0 | `ReasoningAgent` の型アサーション |
| `GetThinkingType` | `core` | Removed in v0.3.0 | v0.2.0 | 公開された代替なし。各アダプターが内部で `Reasoning` を対応付けます |
| `GetThinkingConfig` | `core` | Removed in v0.3.0 | v0.2.0 | 公開された代替なし。各アダプターが内部で `Reasoning` を対応付けます |
| `ThinkingBudget` | `core` | Removed in v0.3.0 | v0.2.0 | 公開された代替なし。各アダプターが内部で `Reasoning` を対応付けます |
| `RateLimitCooldown` | `core` | Removed in v0.3.0 | v0.2.0 | 公開された代替なし |

## 関連ページ

- [推論レベル](/ja/core-concepts-reasoning)
- [リリースノート](/released/)
