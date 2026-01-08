package scaling

import (
	"context"
	"testing"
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

func TestLLMGeneratorParses(t *testing.T) {
	gen := NewLLMGenerator(stubLLM{resp: `[{"response":"a","score":0.7}]`})
	items, err := gen.Generate(context.Background(), "q", 1)
	if err != nil {
		t.Fatalf("generate: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item")
	}
}

func TestLLMSelectorParses(t *testing.T) {
	selector := NewLLMSelector(stubLLM{resp: `{"index":0,"reason":"ok"}`})
	best, err := selector.Select(context.Background(), []Generation{{Response: "a", Score: 0.1}})
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if best.Response != "a" {
		t.Fatalf("expected a")
	}
}

func TestLLMCriticParses(t *testing.T) {
	critic := NewLLMCritic(stubLLM{resp: `{"notes":"ok","should_stop":true}`})
	crit, err := critic.Critique(context.Background(), "q", "r")
	if err != nil {
		t.Fatalf("critique: %v", err)
	}
	if !crit.ShouldStop {
		t.Fatalf("expected stop")
	}
}

func TestLLMRefinerParses(t *testing.T) {
	refiner := NewLLMRefiner(stubLLM{resp: `{"response":"better"}`})
	out, err := refiner.Refine(context.Background(), "q", "r", Critique{Notes: "n"})
	if err != nil {
		t.Fatalf("refine: %v", err)
	}
	if out != "better" {
		t.Fatalf("expected better")
	}
}

func TestLLMContrastParses(t *testing.T) {
	analyzer := NewLLMContrastAnalyzer(stubLLM{resp: `{"success_patterns":["a"],"failure_patterns":["b"],"key_difference":"k"}`})
	out, err := analyzer.Analyze(context.Background(), ContrastInput{Query: "q", Successes: []string{"a"}, Failures: []string{"b"}})
	if err != nil {
		t.Fatalf("analyze: %v", err)
	}
	if out.KeyDifference == "" {
		t.Fatalf("expected key difference")
	}
}

func TestLLMABVerifierParses(t *testing.T) {
	verifier := NewLLMABVerifier(stubLLM{resp: `{"control_score":0.4,"candidate_score":0.6,"winner":"candidate"}`})
	out, err := verifier.Verify(context.Background(), SCECContainer{ID: "c"})
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if out.Winner != "candidate" {
		t.Fatalf("expected candidate")
	}
}
