package sdk

import (
	"context"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/learning"
	"reasoningbank/pkg/retriever"
	"reasoningbank/pkg/storage"
)

type Service struct {
	store     storage.PatternStore
	retriever *retriever.Retriever
}

func New(store storage.PatternStore, retr *retriever.Retriever) *Service {
	return &Service{store: store, retriever: retr}
}

func (s *Service) StorePattern(ctx context.Context, pattern core.Pattern) error {
	now := time.Now()
	if pattern.CreatedAt.IsZero() {
		pattern.CreatedAt = now
	}
	pattern.UpdatedAt = now
	if pattern.Version == 0 {
		pattern.Version = 1
	}
	return s.store.Upsert(ctx, pattern)
}

func (s *Service) GetPattern(ctx context.Context, id string) (core.Pattern, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) DeletePattern(ctx context.Context, id string) error {
	return s.store.Delete(ctx, id)
}

func (s *Service) ListPatterns(ctx context.Context, limit int, offset int) ([]core.Pattern, error) {
	return s.store.List(ctx, limit, offset)
}

func (s *Service) RetrievePatterns(ctx context.Context, query string, filter core.PatternFilter) ([]storage.PatternSearchResult, error) {
	return s.retriever.Retrieve(ctx, query, filter)
}

func (s *Service) RecordOutcome(ctx context.Context, patternID string, outcome core.OutcomeStatus) (core.Pattern, error) {
	existing, err := s.store.Get(ctx, patternID)
	if err != nil {
		return core.Pattern{}, err
	}
	updated := learning.MergePattern(existing, existing, outcome)
	updated.Vector = existing.Vector
	if err := s.store.Upsert(ctx, updated); err != nil {
		return core.Pattern{}, err
	}
	return updated, nil
}
