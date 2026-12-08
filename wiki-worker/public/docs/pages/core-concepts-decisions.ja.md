# 判定質問

テキストについてモデルに型付きの質問をし、質問ごとに確率で重み付けされた回答を 1 つ受け取る方法を説明します。

## 判定 agent の選択

判定の呼び出しは `state`（判定の対象となる内容）と名前付きの質問の集合を送り、生成テキストではなく構造化された回答を受け取ります。対応しているプロバイダーは 2 つで、どちらも `router.NewDecision` で生成します。

| 名前 | 上流 | モデルの例 |
|---|---|---|
| `typesafe@<model>` | `POST https://api.typesafe.ai/v1/systemone` | `typesafe@jev-latest` |
| `openrouter@<model>` | `POST https://openrouter.ai/api/alpha/decisions` | `openrouter@typesafe/jev-1.13` |

```go
agent, err := router.NewDecision(router.Config{Name: "typesafe@jev-latest", APIKey: key})
```

`router.NewDecision` が受け付けるのはこの 2 つの接頭辞だけで、それ以外の接頭辞では `[Invalid] router.NewDecision: ...` を返します。`router.New` が返す `openrouter` のチャット agent も `llmrouter.DecisionAgent` を実装しているため、既存の OpenRouter agent を二重に生成せず、アサーションで使えます。

```go
decider, ok := agent.(llmrouter.DecisionAgent)
```

## 質問する

```go
result, err := agent.Decide(ctx,
	"Our API started returning 500 errors 20 minutes ago and we cannot process orders.",
	map[string]llmrouter.DecisionQuestion{
		"department": {
			Type:         llmrouter.DecisionChoice,
			Instructions: "Which team should handle this",
			Criteria: map[string]string{
				"billing":   "Payment or subscription issues",
				"technical": "Bugs or integration problems",
				"sales":     "Pricing or account questions",
			},
		},
		"frustration": {
			Type:         llmrouter.DecisionScore,
			Instructions: "How frustrated the customer appears",
			Criteria:     []string{"Calm, just stating facts", "Frustrated but civil", "Very angry"},
		},
		"is_urgent": {
			Type:         llmrouter.DecisionNoul,
			Instructions: "The message conveys urgency or time-sensitivity",
		},
	})
if err != nil {
	return err
}
fmt.Println(result.Answers["department"].Choice, result.Answers["is_urgent"].Noul)
```

`state` は JSON にエンコードできる任意の値です。文字列、関連するフィールドの map、スライスのいずれも使えます。質問の名前は呼び出し側が決め、`result.Answers` のキーとして返ってきます。

## 質問の種類

| `Type` | `Criteria` | 回答のフィールド |
|---|---|---|
| `DecisionNoul` | 任意。何を yes / no とみなすかを説明する `map[string]string{"true": ..., "false": ...}` | 0–1 の `Noul`。1 に近いほど true、0 に近いほど false、0.5 付近は不確か |
| `DecisionChoice` | 必須。選択肢名 → 説明の map（説明が空の選択肢は名前だけで判定） | `Choice`（最も確率の高い選択肢）、`Confidence`、選択肢ごとの `Probabilities` |
| `DecisionScore` | 必須。レベルを順に並べたスライス（インデックス 0 が最初） | `Score`（確率で重み付けしたレベル。小数になることがある）、`Confidence`、`Legend`（レベルのインデックス → 基準）、レベルごとの `Probabilities` |

`Instructions` と `Criteria` は `any` で、書いたとおりに送られるため、文字列、map、スライスのどれでも使えます。noul の回答には信頼度がないため、`Confidence` はポインターです。

## 両方のプロバイダーで動く質問の書き方

2 つのプロバイダーは同じリクエスト形式を受け付けますが、検証のしかたが異なります。

| ルール | `typesafe` | `openrouter` |
|---|---|---|
| すべての質問の `Instructions` | 任意 | 必須 |
| noul の `Criteria` | `true` と `false` はそれぞれ任意 | 指定する場合は両方のキーが必須 |
| score のレベル数 | 1–10 | 1 以上 |
| choice の選択肢数 | 1–255 | 1 以上 |
| `result.Usage.CacheRead` | 常に 0 | キャッシュされた入力トークン |
| `result.Model` | 具体的なバージョン（例：`jev-1.13.0`） | 具体的なバージョン（例：`typesafe/jev-1.13-20260917`） |

すべての質問に `Instructions` を付け、noul の `Criteria` は両方のキーを送るかまったく送らないかにし、score を 10 レベル以内に収めれば、1 つの `questions` map をどちらのプロバイダーでもそのまま使えます。

## エラー

`Decide` は送信前にリクエストを確認します。モデルが空、`state` が nil、`questions` map が空、または `Type` が `noul` / `choice` / `score` 以外の場合は、ネットワーク呼び出しを行わずに `[Invalid] decision...` を返します。上流の失敗には `HTTPErrorLabel` でラベルが付き、上流のボディが保持されます。

```text
[Denied] typesafe systemone: HTTP 401: {"detail":{"error_type":"authentication_error",...}}
[Denied] openrouter decisions: HTTP 401: {"error":{"message":"Missing Authentication header","code":401}}
[Canceled] typesafe systemone: failed to send: ... context canceled
```

回答を 1 つも含まない 200 のレスポンスは `[Upstream] <label>: response has no answers` を返します。

## 判定モデルの一覧取得

```go
names, err := typesafe.Models(ctx, llmrouter.Config{APIKey: key})
ids, err := openrouter.Models(ctx, llmrouter.Config{APIKey: key}, llmrouter.ModelFilter{DecisionOnly: true})
```

`typesafe.Models` は `GET /v1/models` からモデル名と別名を返します。`DecisionOnly` を指定した `openrouter.Models` は `/api/v1/models?output_modalities=decisions` を読み取ります。

## 関連ページ

- [判定の型](/ja/api-reference-decisions): すべての型、フィールド、レスポンスとの対応
- [モデルフィルター](/ja/core-concepts-model-filters): 他のフラグと並ぶ `DecisionOnly`
- [プロバイダー認証情報](/ja/configuration): `typesafe@` の API キー
