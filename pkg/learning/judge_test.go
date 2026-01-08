package learning

import (
	"context"
	"testing"

	"reasoningbank/pkg/core"
)

type stubLLM struct {
	resp string
}

func (s stubLLM) Complete(ctx context.Context, prompt string) (string, error) { return s.resp, nil }
func (s stubLLM) CompleteWithSchema(ctx context.Context, prompt string, schema string) (string, error) {
	return s.resp, nil
}
func (s stubLLM) ModelName() string              { return "stub" }
func (s stubLLM) MaxContextTokens() int          { return 0 }
func (s stubLLM) SupportsStructuredOutput() bool { return true }
func (s stubLLM) SupportsStreaming() bool        { return false }
func (s stubLLM) Ping(ctx context.Context) error { return nil }
func (s stubLLM) IsAvailable() bool              { return true }

func TestLLMJudgeParsesVerdict(t *testing.T) {
	judge := NewLLMJudge(stubLLM{resp: `{"outcome":"success","confidence":0.8,"reasoning":"ok"}`}, nil)
	out, err := judge.Evaluate(context.Background(), core.Trajectory{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if out.Status != core.OutcomeSuccess {
		t.Fatalf("expected success")
	}
}
