package learning

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/llm"
)

type RuleJudge interface {
	Evaluate(ctx context.Context, trajectory core.Trajectory) (AggregatedOutcome, bool)
}

type LLMJudge struct {
	provider      llm.Provider
	promptBuilder func(core.Trajectory) string
}

func NewLLMJudge(provider llm.Provider, promptBuilder func(core.Trajectory) string) *LLMJudge {
	return &LLMJudge{provider: provider, promptBuilder: promptBuilder}
}

func (j *LLMJudge) Evaluate(ctx context.Context, trajectory core.Trajectory) (AggregatedOutcome, error) {
	prompt := ""
	if j.promptBuilder != nil {
		prompt = j.promptBuilder(trajectory)
	}
	if j.provider == nil {
		return AggregatedOutcome{Status: core.OutcomeUnknown, Confidence: 0.0, Reason: "llm_missing"}, errors.New("llm provider required")
	}
	resp, err := j.provider.CompleteWithSchema(ctx, prompt, "{\"type\":\"object\"}")
	if err != nil {
		return AggregatedOutcome{Status: core.OutcomeUnknown, Confidence: 0.0, Reason: "llm_error"}, err
	}
	verdict, err := parseLLMVerdict(resp)
	if err != nil {
		return AggregatedOutcome{Status: core.OutcomeUnknown, Confidence: 0.0, Reason: "llm_parse_error"}, err
	}
	return verdict, nil
}

type llmVerdict struct {
	Outcome    string  `json:"outcome"`
	Confidence float64 `json:"confidence"`
	Reasoning  string  `json:"reasoning"`
}

func parseLLMVerdict(raw string) (AggregatedOutcome, error) {
	raw = strings.TrimSpace(raw)
	var v llmVerdict
	if err := json.Unmarshal([]byte(raw), &v); err != nil {
		return AggregatedOutcome{}, err
	}
	outcome := strings.ToLower(v.Outcome)
	switch outcome {
	case "success":
		return AggregatedOutcome{Status: core.OutcomeSuccess, Confidence: clamp01(v.Confidence), Reason: v.Reasoning}, nil
	case "failure":
		return AggregatedOutcome{Status: core.OutcomeFailure, Confidence: clamp01(v.Confidence), Reason: v.Reasoning}, nil
	case "partial":
		return AggregatedOutcome{Status: core.OutcomePartial, Confidence: clamp01(v.Confidence), Reason: v.Reasoning}, nil
	default:
		return AggregatedOutcome{Status: core.OutcomeUnknown, Confidence: 0.0, Reason: "invalid_outcome"}, errors.New("invalid outcome")
	}
}

type HybridJudge struct {
	ruleJudge RuleJudge
	llmJudge  *LLMJudge
}

func NewHybridJudge(rule RuleJudge, llmJudge *LLMJudge) *HybridJudge {
	return &HybridJudge{ruleJudge: rule, llmJudge: llmJudge}
}

func (j *HybridJudge) Evaluate(ctx context.Context, trajectory core.Trajectory) (AggregatedOutcome, error) {
	if j.ruleJudge != nil {
		if verdict, ok := j.ruleJudge.Evaluate(ctx, trajectory); ok {
			return verdict, nil
		}
	}
	if j.llmJudge != nil {
		return j.llmJudge.Evaluate(ctx, trajectory)
	}
	return AggregatedOutcome{Status: core.OutcomeUnknown, Confidence: 0.0, Reason: "no_judge"}, nil
}
