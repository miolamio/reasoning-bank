package learning

import (
	"context"
	"errors"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/embedding"
)

type PatternCandidate struct {
	Title       string
	Description string
	Reasoning   string
	Content     string
	Keywords    []string
	PatternType core.PatternType
	Domain      string
}

type ExtractorInput struct {
	Trajectory core.Trajectory
	Outcome    core.OutcomeStatus
	Domain     string
}

type ExtractorLLM interface {
	Extract(ctx context.Context, input ExtractorInput) ([]PatternCandidate, error)
}

type Extractor struct {
	llm       ExtractorLLM
	embedding embedding.Provider
}

func NewExtractor(llm ExtractorLLM, embedder embedding.Provider) *Extractor {
	return &Extractor{llm: llm, embedding: embedder}
}

func (e *Extractor) Extract(ctx context.Context, input ExtractorInput) ([]core.Pattern, error) {
	if e.llm == nil {
		return nil, errors.New("extractor llm is required")
	}
	candidates, err := e.llm.Extract(ctx, input)
	if err != nil {
		return nil, err
	}
	out := make([]core.Pattern, 0, len(candidates))
	for _, cand := range candidates {
		embeddingText := cand.Title + " " + cand.Description + " " + cand.Reasoning
		vec, err := e.embedding.Embed(ctx, embeddingText)
		if err != nil {
			return nil, err
		}
		pattern := core.Pattern{
			ID:          "",
			Version:     1,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			PatternType: cand.PatternType,
			Domain:      cand.Domain,
			Tags:        cand.Keywords,
			Title:       cand.Title,
			Description: cand.Description,
			Reasoning:   cand.Reasoning,
			Content:     cand.Content,
			Trigger:     core.Trigger{Keywords: cand.Keywords},
			Vector:      core.Vector{Embedding: vec},
			Source:      core.Source{SourceType: core.SourceLearned},
		}
		out = append(out, pattern)
	}
	return out, nil
}
