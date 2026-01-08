package learning

import (
	"testing"
	"time"

	"reasoningbank/pkg/core"
)

func TestAggregateSignalsUserExplicit(t *testing.T) {
	signals := []core.FeedbackSignal{
		{Source: SourceExecution, Sentiment: "negative", Weight: 0.8, Timestamp: time.Now()},
		{Source: SourceUserExplicit, Sentiment: "positive", Weight: 1.0, Timestamp: time.Now().Add(1 * time.Minute)},
	}

	out := AggregateSignals(signals)
	if out.Status != core.OutcomeSuccess {
		t.Fatalf("expected success, got %s", out.Status)
	}
}

func TestAggregateSignalsPartialWhenExecutionFailsButValidationPasses(t *testing.T) {
	signals := []core.FeedbackSignal{
		{Source: SourceValidation, Sentiment: "positive", Weight: 0.6, Timestamp: time.Now()},
		{Source: SourceExecution, Sentiment: "negative", Weight: 0.8, Timestamp: time.Now()},
	}

	out := AggregateSignals(signals)
	if out.Status != core.OutcomePartial {
		t.Fatalf("expected partial, got %s", out.Status)
	}
}
