package intentparser

import (
	"context"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/learning"
)

type FeedbackEvent struct {
	TrajectoryID string
	Source       string
	Sentiment    string
	Weight       float64
	Details      map[string]any
}

type FeedbackBinder struct{}

func NewFeedbackBinder() *FeedbackBinder {
	return &FeedbackBinder{}
}

func (b *FeedbackBinder) Bind(ctx context.Context, trajectory *core.Trajectory, event FeedbackEvent) {
	if trajectory == nil {
		return
	}
	trajectory.Signals = append(trajectory.Signals, core.FeedbackSignal{
		Source:    event.Source,
		Sentiment: event.Sentiment,
		Weight:    event.Weight,
		Details:   event.Details,
	})
	outcome := learning.AggregateSignals(trajectory.Signals)
	trajectory.Status = outcome.Status
	trajectory.OutcomeSource = core.SourceImplicit
}
