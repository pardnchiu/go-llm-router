# Fast モード

`ModeFast` が各ベンダーの優先ティアにどう対応するか、そして通知なしのダウングレードをどう検出するかを説明します。

## サポートの確認

サポート状況はモデルの世代によって変わるため、送信前に確認します。

```go
mode := llmrouter.ModeDefault
if llmrouter.SupportFast("claude", "claude-opus-5") {
	mode = llmrouter.ModeFast
}
```

## ベンダーごとの対応

アダプターは、そのモデルで `SupportFast` が true の場合にのみ `ModeFast` を適用します。それ以外の場合、リクエストはデフォルトのティアで送信されます。

| プロバイダー | リクエストの変更 | `SupportFast` が true になるモデル |
|---|---|---|
| `claude` | `"speed": "fast"` と `anthropic-beta: fast-mode-2026-02-01` | `opus-5` または `opus-4-8` を含むモデル |
| `openai` | `service_tier: "priority"` | GPT 5.4 以降（codex モデルは 5.3 以降）。`-pro` と `-nano` は除く |
| `xai`, `grok` | `service_tier: "priority"` | `imagine` 系を除くすべてのモデル |
| `openrouter` | `service_tier: "priority"` | 対応するベンダーのルールを満たす `openai/`、`google/`、`x-ai/` のモデル |

`SupportFast("gemini", ...)` は `gemini-3.5-flash`、`gemini-3.1-flash-lite`、`gemini-3.1-pro`、`gemini-3-flash`、`gemini-2.5-pro`、`gemini-2.5-flash` の接頭辞で true を返しますが、これを反映するのは `openrouter` だけです。`gemini` アダプターは、表にない他のすべてのプロバイダーと同様に `Mode` を無視します。

## ダウングレードの警告

fast リクエストの後、アダプターは実際に処理されたティア（`service_tier`、または Claude の `usage.speed`）を `WarnFastDowngrade` に渡します。その値が空、`fast`、`priority` のいずれでもない場合は警告をログに出します。fast として課金されたリクエストが通知なしにダウングレードされると、コストとレイテンシの両方が把握できなくなるためです。

## 関連ページ

- [推論レベル](/ja/core-concepts-reasoning)
- [推論とモードのシンボル](/ja/api-reference-reasoning): シグネチャ
