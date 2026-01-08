package learning

import (
	"context"
	"testing"

	"reasoningbank/pkg/core"
)

type stubLLMProvider struct {
	resp string
}

func (s stubLLMProvider) Complete(ctx context.Context, prompt string) (string, error) {
	return s.resp, nil
}
func (s stubLLMProvider) CompleteWithSchema(ctx context.Context, prompt string, schema string) (string, error) {
	return s.resp, nil
}
func (s stubLLMProvider) ModelName() string              { return "stub" }
func (s stubLLMProvider) MaxContextTokens() int          { return 0 }
func (s stubLLMProvider) SupportsStructuredOutput() bool { return true }
func (s stubLLMProvider) SupportsStreaming() bool        { return false }
func (s stubLLMProvider) Ping(ctx context.Context) error { return nil }
func (s stubLLMProvider) IsAvailable() bool              { return true }

func TestLLMExtractorParsesCandidates(t *testing.T) {
	llm := stubLLMProvider{resp: `[{"title":"T","description":"D","reasoning":"R","content":"C","keywords":["k"],"pattern_type":"positive","domain":"policy"}]`}
	extractor := NewLLMExtractor(llm)
	items, err := extractor.Extract(context.Background(), ExtractorInput{Trajectory: core.Trajectory{Query: "q", Response: "r"}, Outcome: core.OutcomeSuccess, Domain: "policy"})
	if err != nil {
		t.Fatalf("extract: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item")
	}
	if items[0].PatternType != core.PatternPositive {
		t.Fatalf("expected positive")
	}
}
