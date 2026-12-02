package agy

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	llmrouter "github.com/pardnchiu/go-llm-router/core"
	go_pkg_utils "github.com/pardnchiu/go-pkg/utils"
)

const (
	QUOTA_GROUP_GEMINI = "Gemini Models"
	QUOTA_GROUP_OTHER  = "Claude and GPT models"
	QUOTA_FIVE_HOUR    = "Five Hour Limit Remaining"
	QUOTA_WEEK         = "Weekly Limit Remaining"
)

func Usage(ctx context.Context, config llmrouter.Config) (llmrouter.UsageRemaining, error) {
	if config.Model == "" {
		return llmrouter.UsageRemaining{}, fmt.Errorf("[Invalid] agy: Usage: Model is required to pick the quota group")
	}
	if err := CheckBinary(); err != nil {
		return llmrouter.UsageRemaining{}, err
	}
	dir, err := workspace()
	if err != nil {
		return llmrouter.UsageRemaining{}, err
	}

	cmd := exec.CommandContext(ctx, "agy", "-p", "/usage")
	cmd.Dir = dir
	stderr := &limitedBuffer{}
	cmd.Stderr = stderr
	raw, err := cmd.Output()
	if err != nil {
		return llmrouter.UsageRemaining{}, fmt.Errorf("[Upstream] agy: /usage: %w: %s", err, stderr.String())
	}

	group := QUOTA_GROUP_OTHER
	if strings.HasPrefix(config.Model, "gemini") {
		group = QUOTA_GROUP_GEMINI
	}

	dic := map[string]float64{}
	for line := range strings.SplitSeq(string(raw), "\n") {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if len(fields) < 3 || fields[0] != group {
			continue
		}
		value, err := strconv.ParseFloat(strings.TrimSuffix(fields[2], "%"), 64)
		if err != nil {
			return llmrouter.UsageRemaining{}, fmt.Errorf("[Upstream] strconv: ParseFloat %q: %w", fields[2], err)
		}
		dic[fields[1]] = value
	}

	fiveHour, hasFiveHour := dic[QUOTA_FIVE_HOUR]
	week, hasWeek := dic[QUOTA_WEEK]
	if !hasFiveHour || !hasWeek {
		return llmrouter.UsageRemaining{}, fmt.Errorf("[Upstream] agy: /usage: no %q limits in output: %s", group, go_pkg_utils.TruncateString(strings.TrimSpace(string(raw)), 200))
	}
	return llmrouter.UsageRemaining{FiveHour: &fiveHour, Week: &week}, nil
}
