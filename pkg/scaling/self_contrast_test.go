package scaling

import (
	"context"
	"testing"
)

type stubAnalyzer struct{}

func (s stubAnalyzer) Analyze(ctx context.Context, input ContrastInput) (ContrastResult, error) {
	return ContrastResult{SuccessPatterns: []string{"ok"}, FailurePatterns: []string{"bad"}, KeyDifference: "delta"}, nil
}

func TestSelfContrastRequiresBothSides(t *testing.T) {
	analyzer := stubAnalyzer{}
	contrast := NewSelfContrast(analyzer)
	_, err := contrast.Run(context.Background(), ContrastInput{Query: "q", Successes: []string{"a"}, Failures: nil})
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestSelfContrastRuns(t *testing.T) {
	analyzer := stubAnalyzer{}
	contrast := NewSelfContrast(analyzer)
	result, err := contrast.Run(context.Background(), ContrastInput{Query: "q", Successes: []string{"a"}, Failures: []string{"b"}})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if result.KeyDifference == "" {
		t.Fatalf("expected key difference")
	}
}
