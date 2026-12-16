package llmrouter

import (
	"context"
	"slices"
)

type preloadToolsKey struct{}

func WithPreloadTools(ctx context.Context, names []string) context.Context {
	if len(names) == 0 {
		return ctx
	}
	return context.WithValue(ctx, preloadToolsKey{}, slices.Clone(names))
}

func PreloadTools(ctx context.Context) []string {
	if ctx == nil {
		return nil
	}
	names, _ := ctx.Value(preloadToolsKey{}).([]string)
	return names
}
