package intentparser

import (
	"fmt"
	"strings"

	"reasoningbank/pkg/core"
)

type FormatMode string

const (
	FormatFull    FormatMode = "full"
	FormatCompact FormatMode = "compact"
	FormatMinimal FormatMode = "minimal"
)

type FormatOptions struct {
	Mode      FormatMode
	MaxTokens int
}

type PatternFormatter struct{}

func NewPatternFormatter() *PatternFormatter {
	return &PatternFormatter{}
}

func (f *PatternFormatter) Format(patterns []core.Pattern, opts FormatOptions) string {
	if len(patterns) == 0 {
		return ""
	}
	mode := opts.Mode
	if mode == "" {
		mode = FormatFull
	}
	sections := make([]string, 0, len(patterns))
	for _, p := range patterns {
		sections = append(sections, formatPattern(p, mode))
	}
	return "## LEARNED STRATEGIES\n\n" + strings.Join(sections, "\n\n")
}

func formatPattern(p core.Pattern, mode FormatMode) string {
	switch mode {
	case FormatMinimal:
		return fmt.Sprintf("- %s: %s", p.Title, p.Content)
	case FormatCompact:
		return fmt.Sprintf("### %s\n- When: %s\n- Do: %s", p.Title, p.Description, p.Content)
	default:
		return fmt.Sprintf("### %s\nType: %s\nWhen: %s\nWhy: %s\nDo: %s", p.Title, p.PatternType, p.Description, p.Reasoning, p.Content)
	}
}
