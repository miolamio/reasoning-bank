package retriever

import (
	"testing"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/storage"
)

func TestRankerOrdersByCombinedScore(t *testing.T) {
	retr := New(nil, nil, Config{TopK: 2})
	now := time.Now()

	candidates := []storage.PatternSearchResult{
		{
			Pattern: core.Pattern{
				ID:      "a",
				Metrics: core.Metrics{Confidence: 0.9, SuccessCount: 9, FailureCount: 1, LastUsedAt: now},
			},
			Score: 0.5,
		},
		{
			Pattern: core.Pattern{
				ID:      "b",
				Metrics: core.Metrics{Confidence: 0.2, SuccessCount: 1, FailureCount: 9, LastUsedAt: now.Add(-24 * time.Hour)},
			},
			Score: 0.9,
		},
	}

	results := retr.rank(candidates)
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Pattern.ID != "a" {
		t.Fatalf("expected pattern a first, got %s", results[0].Pattern.ID)
	}
}
