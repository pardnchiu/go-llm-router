package agy

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"sync"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
)

var efforts = []string{"low", "medium", "high", "xhigh", "max"}

type catalog struct {
	bases       []string
	ids         []string
	baseEfforts map[string][]string
}

var (
	catalogMu    sync.Mutex
	catalogCache *catalog
)

func Models(ctx context.Context, _ llmrouter.Config) ([]string, error) {
	c, err := loadCatalog(ctx)
	if err != nil {
		return nil, err
	}
	return slices.Clone(c.bases), nil
}

func loadCatalog(ctx context.Context) (*catalog, error) {
	catalogMu.Lock()
	defer catalogMu.Unlock()
	if catalogCache != nil {
		return catalogCache, nil
	}
	if err := CheckBinary(); err != nil {
		return nil, err
	}
	dir, err := workspace()
	if err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, "agy", "models")
	cmd.Dir = dir
	stderr := &limitedBuffer{}
	cmd.Stderr = stderr
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("[Upstream] agy: models: %w: %s", err, stderr.String())
	}

	c := &catalog{baseEfforts: map[string][]string{}}
	for line := range strings.SplitSeq(string(raw), "\n") {
		id, _, found := strings.Cut(strings.TrimSpace(line), "\t")
		if !found || id == "" || slices.Contains(c.ids, id) {
			continue
		}
		c.ids = append(c.ids, id)
		base, effort := splitEffort(id)
		if !slices.Contains(c.bases, base) {
			c.bases = append(c.bases, base)
		}
		if effort != "" {
			c.baseEfforts[base] = append(c.baseEfforts[base], effort)
		}
	}
	if len(c.ids) == 0 {
		return nil, fmt.Errorf("[Upstream] agy: models: no model in output: %s", stderr.String())
	}
	catalogCache = c
	return c, nil
}

func splitEffort(id string) (string, string) {
	for _, effort := range efforts {
		if base, ok := strings.CutSuffix(id, "-"+effort); ok && base != "" {
			return base, effort
		}
	}
	return id, ""
}

func effortFor(ctx context.Context, model string, reasoning llmrouter.Reasoning) (string, error) {
	c, err := loadCatalog(ctx)
	if err != nil {
		return "", err
	}
	available := c.baseEfforts[model]
	if len(available) == 0 {
		return "", nil
	}
	target := slices.Index(efforts, effortOf(reasoning))
	picked := ""
	for _, effort := range efforts {
		if !slices.Contains(available, effort) {
			continue
		}
		if picked == "" || slices.Index(efforts, effort) <= target {
			picked = effort
		}
		if slices.Index(efforts, effort) >= target {
			break
		}
	}
	return picked, nil
}

func effortOf(reasoning llmrouter.Reasoning) string {
	switch reasoning {
	case llmrouter.ReasoningMedium:
		return "medium"
	case llmrouter.ReasoningHigh:
		return "high"
	case llmrouter.ReasoningXHigh:
		return "xhigh"
	case llmrouter.ReasoningMax:
		return "max"
	}
	return "low"
}
