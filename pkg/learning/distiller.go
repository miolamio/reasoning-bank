package learning

import (
	"context"

	"reasoningbank/pkg/core"
)

type Distiller struct {
	processor *Processor
}

func NewDistiller(processor *Processor) *Distiller {
	return &Distiller{processor: processor}
}

func (d *Distiller) Distill(ctx context.Context, trajectories []core.Trajectory, domain string) ([]core.Pattern, error) {
	if d.processor == nil {
		return nil, nil
	}
	var out []core.Pattern
	for _, t := range trajectories {
		input := ExtractorInput{Trajectory: t, Outcome: t.Status, Domain: domain}
		patterns, err := d.processor.Process(ctx, input)
		if err != nil {
			return nil, err
		}
		out = append(out, patterns...)
	}
	return out, nil
}
