package retriever

import (
	"testing"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/storage"
)

func BenchmarkRanker(b *testing.B) {
	retr := New(nil, nil, Config{TopK: 10})
	now := time.Now()

	candidates := make([]storage.PatternSearchResult, 0, 100)
	for i := 0; i < 100; i++ {
		candidates = append(candidates, storage.PatternSearchResult{
			Pattern: core.Pattern{
				ID:      "id",
				Metrics: core.Metrics{Confidence: 0.5, SuccessCount: 5, FailureCount: 2, LastUsedAt: now},
			},
			Score: 0.6,
		})
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = retr.rank(candidates)
	}
}
