package texttool

import (
	"context"
	"path/filepath"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
)

func SessionDir(ctx context.Context) string {
	id := llmrouter.SessionID(ctx)
	if id == "." || !filepath.IsLocal(id) || strings.ContainsAny(id, `/\`) {
		return llmrouter.SessionUUID(ctx)
	}
	return id
}
