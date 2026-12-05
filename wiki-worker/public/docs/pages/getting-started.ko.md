# 시작하기

`go-llm-router`를 설치하고, `provider@model` 이름으로 Agent를 얻은 뒤 첫 요청을 보냅니다.

## 요구 사항

- Go 1.25 이상
- `github.com/pardnchiu/go-pkg` v0.13.14. 유일한 직접 의존성이며 `go get`으로 함께 설치됨
- 대상 공급자의 자격 증명: API 키, Copilot·Codex·Grok용 OAuth 토큰, 또는 CLI 공급자용으로 `PATH`에 있는 로그인된 CLI(`claude-code`는 `claude`, `agy`는 `agy`, 둘 다 `EnableBinary: true` 필요)
- `core/oauth`를 통한 토큰 저장은 go-pkg keychain을 사용: darwin에서는 macOS Keychain, 그 외에서는 `secret-tool`을 사용하며 `.secrets` 파일로 대체

## 설치

```bash
go get github.com/pardnchiu/go-llm-router
```

소스에서 빌드:

```bash
git clone https://github.com/pardnchiu/go-llm-router.git
cd go-llm-router
go build ./...
```

## 첫 요청 보내기

`Send`는 항상 다섯 개의 인자를 받습니다: context, 메시지, 도구 정의(`nil` 허용), `Reasoning` 수준, `Mode`. 모든 공급자가 이 시그니처를 공유하므로 모델을 바꿔도 요청 루프는 바뀌지 않습니다.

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

오류와 함께 업스트림 HTTP 상태가 반환되므로, 재시도 정책은 오류 문자열을 파싱하지 않고 `code`로 분기할 수 있습니다.

## 다음 단계

- [모델 라우팅](/ko/core-concepts-routing): `Name`만 바꿔 공급자 전환
- [스트리밍](/ko/core-concepts-streaming): 답변을 이벤트로 수신
- [모델 필터](/ko/core-concepts-model-filters): 공급자가 제공하는 모델 나열
- [공급자 자격 증명](/ko/configuration): 공급자별로 필요한 항목
