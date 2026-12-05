# カスタムエンドポイント

ルーターの接続先を、セルフホストやサードパーティの OpenAI 互換エンドポイント、または Cloudflare Workers AI に向ける方法を説明します。

## セルフホストとサードパーティの互換エンドポイント

```go
// インスタンス名を明示する。Name() は lmstudio@qwen3-30b を返す
agent, err := router.New(router.Config{
	Name:    "compat[lmstudio]@qwen3-30b",
	BaseURL: "http://127.0.0.1:1234/v1",
	APIKey:  "not-needed",
})

// 未知の接頭辞は compat にフォールバックし、Name() には接頭辞がそのまま残る
agent, err = router.New(router.Config{
	Name:    "groq@llama-3.3-70b",
	BaseURL: "https://api.groq.com/openai/v1",
	APIKey:  os.Getenv("GROQ_API_KEY"),
})
```

## Cloudflare Workers AI

```go
agent, err := router.New(router.Config{
	Name:      "cloudflare@@cf/meta/llama-3.3-70b-instruct-fp8-fast",
	APIKey:    os.Getenv("CLOUDFLARE_API_KEY"),
	AccountID: os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
	GatewayID: os.Getenv("CLOUDFLARE_GATEWAY_ID"),
})
```

モデル一覧はモデル ID のマーカーではなく Workers AI のタスク名で絞り込むため、`ModelFilter{STTOnly: true}` は `Automatic Speech Recognition` タスクを選びます。

## 関連ページ

- [モデルルーティング](/ja/core-concepts-routing): 未知の接頭辞の書き換え方
