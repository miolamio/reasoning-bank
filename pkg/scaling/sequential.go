package scaling

import (
	"context"
	"errors"
)

type Critique struct {
	Notes      string
	ShouldStop bool
}

type Critic interface {
	Critique(ctx context.Context, query string, response string) (Critique, error)
}

type Refiner interface {
	Refine(ctx context.Context, query string, response string, critique Critique) (string, error)
}

type SequentialScaler struct {
	critic  Critic
	refiner Refiner
	maxIter int
}

func NewSequentialScaler(critic Critic, refiner Refiner, maxIter int) *SequentialScaler {
	if maxIter <= 0 {
		maxIter = 3
	}
	return &SequentialScaler{critic: critic, refiner: refiner, maxIter: maxIter}
}

func (s *SequentialScaler) Run(ctx context.Context, query string, initial string) (string, []Critique, error) {
	if s.critic == nil || s.refiner == nil {
		return "", nil, errors.New("critic_and_refiner_required")
	}
	current := initial
	critiques := make([]Critique, 0, s.maxIter)
	for i := 0; i < s.maxIter; i++ {
		crit, err := s.critic.Critique(ctx, query, current)
		if err != nil {
			return current, critiques, err
		}
		critiques = append(critiques, crit)
		if crit.ShouldStop {
			return current, critiques, nil
		}
		refined, err := s.refiner.Refine(ctx, query, current, crit)
		if err != nil {
			return current, critiques, err
		}
		if refined == current {
			return current, critiques, nil
		}
		current = refined
	}
	return current, critiques, nil
}
