# 이미지 타입

이미지 옵션, 결과, 공급자별 엔드포인트, 이미지 헬퍼를 정리합니다.

## 옵션과 결과

```go
type ImageOptions struct {
	AspectRatio string // "1:1" "16:9" "4:3"
	Size        string // "1k" "2k" "4k"
	Quality     string // "low" "medium" "high"
	RefImageB64 string
	RefMime     string
}

type ImageResult struct {
	B64      string
	MimeType string
	Revised  string
}
```

## 공급자별 엔드포인트

| 공급자 | 엔드포인트 | 결과 |
|---|---|---|
| `openai` | `/v1/images/generations`, 참조 이미지가 있으면 `/v1/images/edits` | PNG(`output_format`), `Revised` 설정 |
| `codex` | ChatGPT Codex Responses의 `image_generation` 도구 | 결과 이벤트의 `output_format`, 없으면 PNG; `Revised` 설정 |
| `gemini` | `:generateContent` | 응답의 `inlineData.mimeType` |
| `xai` / `grok` | `/v1/images/generations`, 참조 이미지가 있으면 `/v1/images/edits` | 응답의 `mime_type`, 없으면 JPEG |
| `openrouter` | `/api/v1/images` | 응답의 `media_type`, 없으면 PNG |

## 헬퍼

| 함수 | 시그니처 |
|---|---|
| `ImagePixelSize` | `func(opts ImageOptions) string`; `Size`는 짧은 변에 적용됩니다 |
| `DataURI` | `func(mime, b64 string) string` |

## 관련 문서

- [이미지 생성](/ko/core-concepts-images)
