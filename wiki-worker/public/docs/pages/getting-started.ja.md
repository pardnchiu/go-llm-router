# はじめに

`go-llm-router` をインストールし、`provider@model` という名前から Agent を取得して、最初のリクエストを送ります。

## 要件

- Go 1.25 以降
- `github.com/pardnchiu/go-pkg` v0.13.14。唯一の直接の依存関係で、`go get` で取得されます
- 対象プロバイダーの認証情報：API キー、Copilot / Codex / Grok 用の OAuth トークン、または CLI プロバイダー用に `PATH` 上でログイン済みの CLI（`claude-code` には `claude`、`agy` には `agy`。どちらも `EnableBinary: true` が必要）
- `core/oauth` によるトークンの保存には go-pkg のキーチェーンを使います。darwin では macOS キーチェーン、それ以外では `secret-tool` を使い、`.secrets` ファイルにフォールバックします

## インストール

```bash
go get github.com/pardnchiu/go-llm-router
```

ソースからビルドする場合：

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

## 最初のリクエストを送る

`Send` は常に 5 つの引数を取ります。context、メッセージ、ツール定義（`nil` も可）、`Reasoning` レベル、`Mode` です。すべてのプロバイダーがこのシグネチャを共有しているため、モデルを切り替えてもリクエストのループを変える必要はありません。

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/pardnchiu/go-llm-router/core"
	"github.com/pardnchiu/go-llm-router/core/router"
)

func main() {
	agent, err := router.New(router.Config{
		Name:   "claude@claude-opus-5",
		APIKey: os.Getenv("ANTHROPIC_API_KEY"),
	})
	if err != nil {
		log.Fatalf("router.New: %v", err)
	}

	out, code, err := agent.Send(context.Background(),
		[]llmrouter.Message{{Role: "user", Content: "Summarize Go generics in one sentence."}},
		nil, llmrouter.ReasoningDefault, llmrouter.ModeDefault)
	if err != nil {
		log.Fatalf("Send: http %d: %v", code, err)
	}
	if len(out.Choices) == 0 {
		log.Fatal("no choices returned")
	}

	fmt.Println(out.Choices[0].Message.Content)
	fmt.Printf("input=%d output=%d cache_read=%d\n",
		out.Usage.Input, out.Usage.Output, out.Usage.CacheRead)
}
```

エラーには上流の HTTP ステータスが一緒に返るため、リトライ方針はエラー文字列をパースせずに `code` で分岐できます。

## 次のステップ

- [モデルルーティング](/ja/core-concepts-routing): `Name` を変えてプロバイダーを切り替える
- [ストリーミング](/ja/core-concepts-streaming): 回答をイベントとして受け取る
- [モデルフィルター](/ja/core-concepts-model-filters): プロバイダーが提供するモデルを一覧する
- [プロバイダー認証情報](/ja/configuration): 各プロバイダーに必要なもの
