package scaling

import (
	"context"
	"errors"
	"sort"
)

type Generation struct {
	Response string
	Score    float64
	Meta     map[string]any
}

type Generator interface {
	Generate(ctx context.Context, query string, n int) ([]Generation, error)
}

type Selector interface {
	Select(ctx context.Context, candidates []Generation) (Generation, error)
}

type ParallelScaler struct {
	generator Generator
	selector  Selector
}

func NewParallelScaler(generator Generator, selector Selector) *ParallelScaler {
	return &ParallelScaler{generator: generator, selector: selector}
}

func (p *ParallelScaler) Run(ctx context.Context, query string, n int) (Generation, []Generation, error) {
	if p.generator == nil {
		return Generation{}, nil, errors.New("generator_required")
	}
	if n <= 0 {
		n = 1
	}
	candidates, err := p.generator.Generate(ctx, query, n)
	if err != nil {
		return Generation{}, nil, err
	}
	if len(candidates) == 0 {
		return Generation{}, candidates, errors.New("no_candidates")
	}
	if p.selector == nil {
		best := candidates[0]
		for _, cand := range candidates[1:] {
			if cand.Score > best.Score {
				best = cand
			}
		}
		return best, candidates, nil
	}
	best, err := p.selector.Select(ctx, candidates)
	return best, candidates, err
}

type ScoreSelector struct{}

func (s ScoreSelector) Select(ctx context.Context, candidates []Generation) (Generation, error) {
	if len(candidates) == 0 {
		return Generation{}, errors.New("no_candidates")
	}
	copy := append([]Generation(nil), candidates...)
	sort.SliceStable(copy, func(i, j int) bool {
		return copy[i].Score > copy[j].Score
	})
	return copy[0], nil
}
