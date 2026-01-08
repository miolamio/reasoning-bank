package learning

import (
	"testing"
	"time"

	"reasoningbank/pkg/core"
)

func TestMergePatternConfidenceUpdate(t *testing.T) {
	base := core.Pattern{
		ID:        "id",
		Version:   1,
		UpdatedAt: time.Now(),
		Metrics:   core.Metrics{Confidence: 0.5, SuccessCount: 1, FailureCount: 0},
	}

	updated := MergePattern(base, base, core.OutcomeSuccess)
	if updated.Metrics.Confidence <= base.Metrics.Confidence {
		t.Fatalf("expected confidence to increase")
	}
	if updated.Version != base.Version+1 {
		t.Fatalf("expected version increment")
	}
}
