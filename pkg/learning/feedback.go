package learning

import (
	"strings"
	"time"

	"reasoningbank/pkg/core"
)

const (
	SourceUserExplicit = "user_explicit"
	SourceUserImplicit = "user_implicit"
	SourceExecution    = "execution"
	SourceValidation   = "validation"
	SourceJudge        = "judge"
)

type AggregatedOutcome struct {
	Status     core.OutcomeStatus
	Confidence float64
	Reason     string
}

func AggregateSignals(signals []core.FeedbackSignal) AggregatedOutcome {
	if len(signals) == 0 {
		return AggregatedOutcome{Status: core.OutcomeUnknown, Confidence: 0.0, Reason: "no_signals"}
	}

	latestExplicit, ok := latestSignalBySource(signals, SourceUserExplicit)
	if ok {
		return sentimentToOutcome(latestExplicit.Sentiment, 1.0, "user_explicit")
	}

	validation, hasValidation := latestSignalBySource(signals, SourceValidation)
	execution, hasExecution := latestSignalBySource(signals, SourceExecution)
	if hasValidation && hasExecution {
		if isNegative(execution.Sentiment) && isPositive(validation.Sentiment) {
			return AggregatedOutcome{Status: core.OutcomePartial, Confidence: 0.5, Reason: "execution_failure_schema_valid"}
		}
	}

	var weightedSum float64
	var weightTotal float64
	for _, sig := range signals {
		weight := sig.Weight
		if weight <= 0 {
			weight = 0.4
		}
		bonus := recencyBonus(sig.Timestamp)
		weightedSum += weight * bonus * sentimentScore(sig.Sentiment)
		weightTotal += weight * bonus
	}

	if weightTotal == 0 {
		return AggregatedOutcome{Status: core.OutcomeUnknown, Confidence: 0.0, Reason: "zero_weight"}
	}

	avg := weightedSum / weightTotal
	if avg > 0.2 {
		return AggregatedOutcome{Status: core.OutcomeSuccess, Confidence: clamp01(avg), Reason: "weighted_positive"}
	}
	if avg < -0.2 {
		return AggregatedOutcome{Status: core.OutcomeFailure, Confidence: clamp01(-avg), Reason: "weighted_negative"}
	}
	return AggregatedOutcome{Status: core.OutcomePartial, Confidence: 0.4, Reason: "mixed_signals"}
}

func latestSignalBySource(signals []core.FeedbackSignal, source string) (core.FeedbackSignal, bool) {
	var latest core.FeedbackSignal
	found := false
	for _, sig := range signals {
		if sig.Source != source {
			continue
		}
		if !found || sig.Timestamp.After(latest.Timestamp) {
			latest = sig
			found = true
		}
	}
	return latest, found
}

func sentimentScore(sentiment string) float64 {
	switch strings.ToLower(sentiment) {
	case "positive":
		return 1.0
	case "negative":
		return -1.0
	default:
		return 0.0
	}
}

func sentimentToOutcome(sentiment string, confidence float64, reason string) AggregatedOutcome {
	if isPositive(sentiment) {
		return AggregatedOutcome{Status: core.OutcomeSuccess, Confidence: confidence, Reason: reason}
	}
	if isNegative(sentiment) {
		return AggregatedOutcome{Status: core.OutcomeFailure, Confidence: confidence, Reason: reason}
	}
	return AggregatedOutcome{Status: core.OutcomePartial, Confidence: 0.4, Reason: reason}
}

func isPositive(sentiment string) bool {
	return strings.ToLower(sentiment) == "positive"
}

func isNegative(sentiment string) bool {
	return strings.ToLower(sentiment) == "negative"
}

func recencyBonus(ts time.Time) float64 {
	if ts.IsZero() {
		return 1.0
	}
	age := time.Since(ts)
	if age < 0 {
		return 1.0
	}
	if age < 24*time.Hour {
		return 1.1
	}
	if age < 7*24*time.Hour {
		return 1.0
	}
	return 0.9
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
