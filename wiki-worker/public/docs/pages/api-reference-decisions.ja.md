# 判定の型

判定のリクエストと結果の型、共通のリクエストビルダーとレスポンスデコーダー、各プロバイダーが呼び出すエンドポイントです。

## インターフェース

```go
type DecisionAgent interface {
	Decide(ctx context.Context, state any, questions map[string]DecisionQuestion) (*DecisionResult, error)
}
```

`*typesafe.Agent` と `*openrouter.Agent` が実装しています。

## 質問

```go
type DecisionType string

const (
	DecisionNoul   DecisionType = "noul"
	DecisionChoice DecisionType = "choice"
	DecisionScore  DecisionType = "score"
)

type DecisionQuestion struct {
	Type         DecisionType
	Instructions any
	Criteria     any
}
```

## 結果

```go
type DecisionAnswer struct {
	Type          DecisionType
	Noul          float64
	Choice        string
	Score         float64
	Confidence    *float64
	Probabilities map[string]float64
	Legend        map[string]any
}

type DecisionResult struct {
	Model   string
	Answers map[string]DecisionAnswer
	Usage   Usage
}
```

| フィールド | 設定される質問の種類 | レスポンスのフィールド |
|---|---|---|
| `Noul` | `noul` | `answers.<name>.noul` |
| `Choice` | `choice` | `answers.<name>.choice` |
| `Score` | `score` | `answers.<name>.score` |
| `Confidence` | `choice`、`score` | `answers.<name>.confidence` |
| `Probabilities` | `choice`（選択肢ごと）、`score`（レベルのインデックスごと） | `answers.<name>.probabilities` |
| `Legend` | `score` | `answers.<name>.legend` |
| `Usage.Input` / `Usage.Output` | すべて | `usage.input_tokens` / `usage.output_tokens` |
| `Usage.CacheRead` | `openrouter` のみ | `usage.input_tokens_details.cached_tokens` |

## 共通ヘルパー

どちらのアダプターも、`core` の同じ関数でリクエストを組み立て、レスポンスをデコードします。

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `DecisionBody` | `func(model string, state any, questions map[string]DecisionQuestion) (map[string]any, error)` | 検証したうえで `{model, state, questions}` を返します。nil の `Instructions` / `Criteria` は省略されます。モデルが空、`state` が nil、`questions` が空、または `Type` が未知の場合は `[Invalid] decision...` を返します |
| `DecisionResponse` | `struct` | 両方の上流レスポンスの形式：`model`、`answers`、`usage` |
| `(DecisionResponse).Result` | `func(label string) (*DecisionResult, error)` | `DecisionResult` に変換します。`answers` が空の場合は `[Upstream] <label>: response has no answers` を返します |
| `HTTPErrorLabel` | `func(code int, err error) string` | HTTP の失敗に付けるエラーラベル。下記を参照 |

## HTTPErrorLabel

アダプターは上流のすべてのエラーにこのラベルを前置するため、呼び出し側はカテゴリで分岐できます。

| 条件 | ラベル |
|---|---|
| `err` が `context.Canceled` をラップ | `Canceled` |
| `err` が `context.DeadlineExceeded` をラップ | `Timeout` |
| `code == 0`（レスポンスなし） | `Unavailable` |
| 400、415、422 | `Invalid` |
| 401、403 | `Denied` |
| 402、413 | `Limit` |
| 404 | `Not found` |
| 409 | `Conflict` |
| 408、504、524 | `Timeout` |
| 429、503、529 | `Unavailable` |
| それ以外（ボディのデコードに失敗した 200 を含む） | `Upstream` |

## プロバイダーごとのエンドポイント

| プロバイダー | パッケージ | エンドポイント | ヘッダー |
|---|---|---|---|
| `typesafe` | `core/api_key/typesafe` | `POST https://api.typesafe.ai/v1/systemone` | `Authorization: Bearer <APIKey>` |
| `openrouter` | `core/api_key/openrouter` | `POST https://openrouter.ai/api/alpha/decisions` | OpenRouter のチャットと同じヘッダー |

## core/api_key/typesafe

| シンボル | シグネチャ | 説明 |
|---|---|---|
| `Agent` | `struct` | 判定専用の agent。`Send` を持たず、`llmrouter.Agent` ではありません |
| `New` | `func(config llmrouter.Config) (*Agent, error)` | `Model` と `APIKey` を使います。`APIKey` が空の場合は `[Denied] typesafe.New: APIKey is required` を返します |
| `(*Agent).Name` | `func() string` | `typesafe@<model>` |
| `(*Agent).Decide` | `DecisionAgent` | `/v1/systemone` を呼び出します |
| `Models` | `func(ctx context.Context, config llmrouter.Config) ([]string, error)` | `GET /v1/models` から取得した名前。タイムアウトは 15 秒で、`ModelFilter` は受け取りません |

## 関連ページ

- [判定質問](/ja/core-concepts-decisions): 質問の種類、プロバイダーごとのルール、例
- [インターフェースとルーター](/ja/api-reference): `router.NewDecision` と `PROVIDER_TYPESAFE`
