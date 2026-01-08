package learning

import (
	"context"
	"errors"
	"github.com/google/uuid"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/storage"
)

type ProcessorConfig struct {
	SimilarityThreshold float64
}

type Processor struct {
	store     storage.PatternStore
	extractor *Extractor
	cfg       ProcessorConfig
}

func NewProcessor(store storage.PatternStore, extractor *Extractor, cfg ProcessorConfig) *Processor {
	if cfg.SimilarityThreshold == 0 {
		cfg.SimilarityThreshold = 0.85
	}
	return &Processor{store: store, extractor: extractor, cfg: cfg}
}

func (p *Processor) Process(ctx context.Context, input ExtractorInput) ([]core.Pattern, error) {
	if p.store == nil {
		return nil, errors.New("pattern store is required")
	}
	if p.extractor == nil {
		return nil, errors.New("extractor is required")
	}
	patterns, err := p.extractor.Extract(ctx, input)
	if err != nil {
		return nil, err
	}

	out := make([]core.Pattern, 0, len(patterns))
	for _, cand := range patterns {
		if cand.ID == "" {
			cand.ID = uuid.NewString()
		}
		results, err := p.store.Search(ctx, cand.Vector.Embedding, core.PatternFilter{Domain: cand.Domain}, 1)
		if err != nil {
			return nil, err
		}
		if len(results) > 0 && results[0].Score >= p.cfg.SimilarityThreshold {
			merged := MergePattern(results[0].Pattern, cand, input.Outcome)
			merged.Vector = cand.Vector
			if err := p.store.Upsert(ctx, merged); err != nil {
				return nil, err
			}
			out = append(out, merged)
			continue
		}
		if err := p.store.Upsert(ctx, cand); err != nil {
			return nil, err
		}
		out = append(out, cand)
	}
	return out, nil
}
