package intentparser

import (
	"strings"
	"testing"

	"reasoningbank/pkg/core"
)

func TestPatternFormatter(t *testing.T) {
	patterns := []core.Pattern{
		{Title: "T1", Description: "D1", Reasoning: "R1", Content: "C1", PatternType: core.PatternPositive},
	}
	formatter := NewPatternFormatter()
	out := formatter.Format(patterns, FormatOptions{Mode: FormatCompact})
	if !strings.Contains(out, "T1") {
		t.Fatalf("expected title in output")
	}
}
