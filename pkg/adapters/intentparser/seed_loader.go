package intentparser

import (
	"context"
	"errors"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/sdk"
)

type SeedLoader struct {
	service  *sdk.Service
	embedder embedding.Provider
}

func NewSeedLoader(service *sdk.Service, embedder embedding.Provider) *SeedLoader {
	return &SeedLoader{service: service, embedder: embedder}
}

func (s *SeedLoader) LoadSeeds(ctx context.Context, path string) ([]core.Pattern, error) {
	if s.service == nil {
		return nil, errors.New("service_required")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var seeds []core.Pattern
	if err := yaml.Unmarshal(data, &seeds); err != nil {
		return nil, err
	}
	for i := range seeds {
		seeds[i].CreatedAt = time.Now()
		seeds[i].UpdatedAt = time.Now()
		if len(seeds[i].Vector.Embedding) == 0 && s.embedder != nil {
			text := seeds[i].Title + " " + seeds[i].Description + " " + seeds[i].Reasoning
			vec, err := s.embedder.Embed(ctx, text)
			if err != nil {
				return nil, err
			}
			seeds[i].Vector.Embedding = vec
			seeds[i].Vector.EmbeddingModel = s.embedder.ModelName()
		}
		if err := s.service.StorePattern(ctx, seeds[i]); err != nil {
			return nil, err
		}
	}
	return seeds, nil
}
