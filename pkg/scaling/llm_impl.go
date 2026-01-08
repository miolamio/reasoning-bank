package scaling

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"reasoningbank/pkg/providers/llm"
)

type LLMGenerator struct {
	provider llm.Provider
}

func NewLLMGenerator(provider llm.Provider) *LLMGenerator {
	return &LLMGenerator{provider: provider}
}

func (g *LLMGenerator) Generate(ctx context.Context, query string, n int) ([]Generation, error) {
	if g.provider == nil {
		return nil, errors.New("llm provider required")
	}
	if n <= 0 {
		n = 1
	}
	prompt := fmt.Sprintf("Generate %d candidate answers for the query. Return JSON array of objects with fields response and score (0..1). Query: %s", n, query)
	resp, err := g.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"array\"}")
	if err != nil {
		return nil, err
	}
	var items []struct {
		Response string  `json:"response"`
		Score    float64 `json:"score"`
	}
	if err := json.Unmarshal([]byte(resp), &items); err != nil {
		return nil, err
	}
	out := make([]Generation, 0, len(items))
	for _, it := range items {
		out = append(out, Generation{Response: it.Response, Score: it.Score})
	}
	return out, nil
}

type LLMSelector struct {
	provider llm.Provider
}

func NewLLMSelector(provider llm.Provider) *LLMSelector {
	return &LLMSelector{provider: provider}
}

func (s *LLMSelector) Select(ctx context.Context, candidates []Generation) (Generation, error) {
	if s.provider == nil {
		return Generation{}, errors.New("llm provider required")
	}
	if len(candidates) == 0 {
		return Generation{}, errors.New("no_candidates")
	}
	payload, _ := json.Marshal(candidates)
	prompt := "Select the best candidate. Return JSON object with fields index (int) and reason. Candidates: " + string(payload)
	resp, err := s.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"object\"}")
	if err != nil {
		return Generation{}, err
	}
	var out struct {
		Index  int    `json:"index"`
		Reason string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		return Generation{}, err
	}
	if out.Index < 0 || out.Index >= len(candidates) {
		return candidates[0], nil
	}
	best := candidates[out.Index]
	if best.Meta == nil {
		best.Meta = map[string]any{}
	}
	best.Meta["selection_reason"] = out.Reason
	return best, nil
}

type LLMCritic struct {
	provider llm.Provider
}

func NewLLMCritic(provider llm.Provider) *LLMCritic {
	return &LLMCritic{provider: provider}
}

func (c *LLMCritic) Critique(ctx context.Context, query string, response string) (Critique, error) {
	if c.provider == nil {
		return Critique{}, errors.New("llm provider required")
	}
	prompt := fmt.Sprintf("Critique the response for query. Return JSON with fields notes and should_stop (bool). Query: %s Response: %s", query, response)
	resp, err := c.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"object\"}")
	if err != nil {
		return Critique{}, err
	}
	var out struct {
		Notes      string `json:"notes"`
		ShouldStop bool   `json:"should_stop"`
	}
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		return Critique{}, err
	}
	return Critique{Notes: out.Notes, ShouldStop: out.ShouldStop}, nil
}

type LLMRefiner struct {
	provider llm.Provider
}

func NewLLMRefiner(provider llm.Provider) *LLMRefiner {
	return &LLMRefiner{provider: provider}
}

func (r *LLMRefiner) Refine(ctx context.Context, query string, response string, critique Critique) (string, error) {
	if r.provider == nil {
		return "", errors.New("llm provider required")
	}
	prompt := fmt.Sprintf("Improve the response based on critique. Return JSON with field response. Query: %s Response: %s Critique: %s", query, response, critique.Notes)
	resp, err := r.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"object\"}")
	if err != nil {
		return "", err
	}
	var out struct {
		Response string `json:"response"`
	}
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		return "", err
	}
	return strings.TrimSpace(out.Response), nil
}

type LLMContrastAnalyzer struct {
	provider llm.Provider
}

func NewLLMContrastAnalyzer(provider llm.Provider) *LLMContrastAnalyzer {
	return &LLMContrastAnalyzer{provider: provider}
}

func (a *LLMContrastAnalyzer) Analyze(ctx context.Context, input ContrastInput) (ContrastResult, error) {
	if a.provider == nil {
		return ContrastResult{}, errors.New("llm provider required")
	}
	payload, _ := json.Marshal(input)
	prompt := "Analyze contrast between successes and failures. Return JSON with success_patterns, failure_patterns, key_difference. Input: " + string(payload)
	resp, err := a.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"object\"}")
	if err != nil {
		return ContrastResult{}, err
	}
	var out struct {
		SuccessPatterns []string `json:"success_patterns"`
		FailurePatterns []string `json:"failure_patterns"`
		KeyDifference   string   `json:"key_difference"`
	}
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		return ContrastResult{}, err
	}
	return ContrastResult{SuccessPatterns: out.SuccessPatterns, FailurePatterns: out.FailurePatterns, KeyDifference: out.KeyDifference}, nil
}

type LLMABVerifier struct {
	provider llm.Provider
}

func NewLLMABVerifier(provider llm.Provider) *LLMABVerifier {
	return &LLMABVerifier{provider: provider}
}

func (v *LLMABVerifier) Verify(ctx context.Context, container SCECContainer) (ABResult, error) {
	if v.provider == nil {
		return ABResult{}, errors.New("llm provider required")
	}
	payload, _ := json.Marshal(container)
	prompt := "Compare control vs candidate using SCEC container. Return JSON with control_score, candidate_score, winner. Input: " + string(payload)
	resp, err := v.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"object\"}")
	if err != nil {
		return ABResult{}, err
	}
	var out struct {
		ControlScore   float64 `json:"control_score"`
		CandidateScore float64 `json:"candidate_score"`
		Winner         string  `json:"winner"`
	}
	if err := json.Unmarshal([]byte(resp), &out); err != nil {
		return ABResult{}, err
	}
	return ABResult{ControlScore: out.ControlScore, CandidateScore: out.CandidateScore, Winner: out.Winner}, nil
}
