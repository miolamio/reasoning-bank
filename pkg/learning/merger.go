package learning

import (
	"time"

	"reasoningbank/pkg/core"
)

func MergePattern(existing core.Pattern, newPattern core.Pattern, outcome core.OutcomeStatus) core.Pattern {
	updated := existing
	updated.Version = existing.Version + 1
	updated.UpdatedAt = time.Now()
	updated.Metrics.UsageCount += 1
	updated.Metrics.LastUsedAt = time.Now()

	switch outcome {
	case core.OutcomeSuccess:
		updated.Metrics.SuccessCount += 1
		updated.Metrics.Confidence = min(0.95, existing.Metrics.Confidence*1.15)
	case core.OutcomeFailure:
		updated.Metrics.FailureCount += 1
		updated.Metrics.Confidence = max(0.05, existing.Metrics.Confidence*0.85)
	case core.OutcomePartial:
		updated.Metrics.Confidence = existing.Metrics.Confidence * 0.95
	default:
		if updated.Metrics.Confidence == 0 {
			updated.Metrics.Confidence = 0.5
		}
	}

	if updated.Metrics.Confidence == 0 {
		updated.Metrics.Confidence = 0.5
	}
	return updated
}

func min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func max(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}
