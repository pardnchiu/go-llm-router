# 残高とクォータ

`Usage` 関数を公開しているプロバイダーパッケージと、それぞれが埋める `UsageRemaining` のフィールドを説明します。

## シグネチャ

以下のパッケージはすべて同じ関数を公開しています。

```go
func Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error)
```

```go
type UsageRemaining struct {
	FiveHour *float64 `json:"five_hour,omitempty"` // 5 時間ウィンドウの残り割合（%）
	Week     *float64 `json:"week,omitempty"`      // 週間ウィンドウの残り割合（%）
	Balance  *float64 `json:"balance,omitempty"`   // アカウント残高または残りクレジット
	Total    *float64 `json:"total,omitempty"`     // 全体クォータの残り割合（%）
}
```

各プロバイダーは自分が報告するフィールドだけを設定し、残りは `nil` のままです。参照外しの前にフィールドを確認してください。

## パッケージごとのフィールド

| パッケージ | 認証情報 | 設定されるフィールド |
|---|---|---|
| `core/oauth/binary/claudecode` | なし（ログイン済みの `claude` CLI を使用） | `FiveHour` / `Week` = `claude -p /usage` の `Current session` / `Current week (all models)` の割合を `100 -` したもの |
| `core/oauth/binary/agy` | `Model`（ログイン済みの `agy` CLI を使用） | `FiveHour` / `Week` = `agy -p /usage` の `Five Hour Limit Remaining` / `Weekly Limit Remaining`。`Model` のクォータグループから読み取ります。`gemini*` モデルは `Gemini Models`、それ以外は `Claude and GPT models` |
| `core/oauth/codex` | `APIKey`、任意で `AccountID` | `FiveHour` / `Week` = プライマリ / セカンダリのレート制限ウィンドウの `100 - used_percent` |
| `core/grok` | `APIKey`（OAuth のアクセストークン。xAI コンソールの API キーは使えません） | `Total` = 残りクレジットの割合 |
| `core/oauth/copilot` | `Token` | `Total` = `chat` の `percent_remaining`。chat の利用枠が 0 の場合は `premium_interactions` の値 |
| `core/api_key/openrouter` | `APIKey` | `Balance` = `total_credits - total_usage` |
| `core/api_key/deepseek` | `APIKey` | `Balance` = 最初の `balance_infos[].total_balance` |

各 Go パッケージ名はパスの最後の要素です（`claudecode`、`agy`、`codex`、`grok`、`copilot`、`openrouter`、`deepseek`）。認証情報が欠けている場合は、リクエストを送る前にエラーを返します。`claudecode.Usage` は CLI がない場合や出力にサブスクリプションの上限が含まれない場合にエラーを返します。`agy.Usage` は `Model` がなければ `[Invalid] agy: Usage: Model is required to pick the quota group`、`agy` が `PATH` にない場合は `[Not found]`、出力にグループの上限のどちらかが欠けている場合は `[Upstream]` を返します。`core/ollamaCloud` の `Usage` は v0.9.3 で削除されました。[削除された API](/ja/api-reference-removed) を参照してください。

## 例

```go
remaining, err := codex.Usage(ctx, llmrouter.Config{APIKey: token.AccessToken, AccountID: token.AccountID})
if err != nil {
	return err
}
if remaining.FiveHour != nil && remaining.Week != nil {
	fmt.Printf("5h: %.0f%% left, week: %.0f%% left\n", *remaining.FiveHour, *remaining.Week)
}
```

## 関連ページ

- [使用量の正規化](/ja/core-concepts-usage): リクエストごとのトークンカウンター
- [インターフェースとルーター](/ja/api-reference#プロバイダーパッケージ): パッケージごとのエクスポート
