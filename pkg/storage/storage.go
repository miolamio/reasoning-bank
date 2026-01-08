package storage

import (
	"context"

	"reasoningbank/pkg/core"
)

type PatternSearchResult struct {
	Pattern core.Pattern
	Score   float64
	Conflicts []string `json:"conflicts,omitempty"`
}

type PatternStore interface {
	Upsert(ctx context.Context, pattern core.Pattern) error
	Get(ctx context.Context, id string) (core.Pattern, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit int, offset int) ([]core.Pattern, error)
	Search(ctx context.Context, vector []float32, filter core.PatternFilter, topK int) ([]PatternSearchResult, error)
}
