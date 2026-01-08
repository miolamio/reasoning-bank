package scaling

import (
	"context"
	"errors"
)

type ContrastInput struct {
	Query     string
	Successes []string
	Failures  []string
}

type ContrastResult struct {
	SuccessPatterns []string
	FailurePatterns []string
	KeyDifference   string
}

type ContrastAnalyzer interface {
	Analyze(ctx context.Context, input ContrastInput) (ContrastResult, error)
}

type SelfContrast struct {
	analyzer ContrastAnalyzer
}

func NewSelfContrast(analyzer ContrastAnalyzer) *SelfContrast {
	return &SelfContrast{analyzer: analyzer}
}

func (s *SelfContrast) Run(ctx context.Context, input ContrastInput) (ContrastResult, error) {
	if s.analyzer == nil {
		return ContrastResult{}, errors.New("analyzer_required")
	}
	if len(input.Successes) == 0 || len(input.Failures) == 0 {
		return ContrastResult{}, errors.New("insufficient_examples")
	}
	return s.analyzer.Analyze(ctx, input)
}
