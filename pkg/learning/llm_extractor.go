package learning

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/llm"
)

type LLMExtractor struct {
	provider llm.Provider
}

func NewLLMExtractor(provider llm.Provider) *LLMExtractor {
	return &LLMExtractor{provider: provider}
}

func (l *LLMExtractor) Extract(ctx context.Context, input ExtractorInput) ([]PatternCandidate, error) {
	if l.provider == nil {
		return nil, errors.New("llm provider required")
	}
	prompt := buildExtractionPrompt(input)
	resp, err := l.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"array\"}")
	if err != nil {
		return nil, err
	}
	var items []struct {
		Title       string   `json:"title"`
		Description string   `json:"description"`
		Reasoning   string   `json:"reasoning"`
		Content     string   `json:"content"`
		Keywords    []string `json:"keywords"`
		PatternType string   `json:"pattern_type"`
		Domain      string   `json:"domain"`
	}
	if err := json.Unmarshal([]byte(resp), &items); err != nil {
		return nil, err
	}
	out := make([]PatternCandidate, 0, len(items))
	for _, it := range items {
		pt := parsePatternType(it.PatternType, input.Outcome)
		domain := it.Domain
		if strings.TrimSpace(domain) == "" {
			domain = input.Domain
		}
		out = append(out, PatternCandidate{
			Title:       it.Title,
			Description: it.Description,
			Reasoning:   it.Reasoning,
			Content:     it.Content,
			Keywords:    it.Keywords,
			PatternType: pt,
			Domain:      domain,
		})
	}
	return out, nil
}

func buildExtractionPrompt(input ExtractorInput) string {
	return fmt.Sprintf("Extract up to 3 reusable patterns from the trajectory. Return JSON array of objects with title, description, reasoning, content, keywords, pattern_type, domain. Outcome: %s. Query: %s. Response: %s",
		input.Outcome, input.Trajectory.Query, input.Trajectory.Response)
}

func parsePatternType(value string, outcome core.OutcomeStatus) core.PatternType {
	switch strings.ToLower(value) {
	case "positive":
		return core.PatternPositive
	case "negative":
		return core.PatternNegative
	case "default":
		return core.PatternDefault
	default:
		if outcome == core.OutcomeFailure {
			return core.PatternNegative
		}
		return core.PatternPositive
	}
}
