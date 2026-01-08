package retriever

import (
	"context"
	"math"
	"sort"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/storage"
)

type Weights struct {
	Similarity  float64
	Confidence  float64
	Recency     float64
	SuccessRate float64
}

type Config struct {
	TopK        int
	Weights     Weights
	RecencyDays int
}

type Retriever struct {
	store     storage.PatternStore
	linkStore storage.PatternLinkStore
	embedding embedding.Provider
	cfg       Config
}

func New(store storage.PatternStore, embedder embedding.Provider, cfg Config) *Retriever {
	return NewWithLinks(store, nil, embedder, cfg)
}

func NewWithLinks(store storage.PatternStore, linkStore storage.PatternLinkStore, embedder embedding.Provider, cfg Config) *Retriever {
	if cfg.TopK == 0 {
		cfg.TopK = 5
	}
	if cfg.RecencyDays == 0 {
		cfg.RecencyDays = 30
	}
	if cfg.Weights == (Weights{}) {
		cfg.Weights = Weights{Similarity: 0.4, Confidence: 0.3, Recency: 0.1, SuccessRate: 0.2}
	}
	return &Retriever{store: store, linkStore: linkStore, embedding: embedder, cfg: cfg}
}

func (r *Retriever) Retrieve(ctx context.Context, query string, filter core.PatternFilter) ([]storage.PatternSearchResult, error) {
	vec, err := r.embedding.Embed(ctx, query)
	if err != nil {
		return nil, err
	}
	candidates, err := r.store.Search(ctx, vec, filter, r.cfg.TopK*2)
	if err != nil {
		return nil, err
	}
	ranked := r.rank(candidates)
	expanded, err := r.expandLinks(ctx, ranked)
	if err != nil {
		return nil, err
	}
	return expanded, nil
}

func (r *Retriever) rank(candidates []storage.PatternSearchResult) []storage.PatternSearchResult {
	if len(candidates) == 0 {
		return candidates
	}
	now := time.Now()
	window := time.Duration(r.cfg.RecencyDays) * 24 * time.Hour
	weights := r.cfg.Weights

	for i := range candidates {
		p := candidates[i].Pattern
		success := float64(p.Metrics.SuccessCount)
		failure := float64(p.Metrics.FailureCount)
		successRate := 0.5
		if success+failure > 0 {
			successRate = success / (success + failure)
		}

		recencyScore := 0.0
		if !p.Metrics.LastUsedAt.IsZero() {
			age := now.Sub(p.Metrics.LastUsedAt)
			if age < 0 {
				age = 0
			}
			recencyScore = math.Max(0, 1.0-float64(age)/float64(window))
		}

		confidence := p.Metrics.Confidence
		if confidence == 0 {
			confidence = 0.5
		}

		score := weights.Similarity*candidates[i].Score +
			weights.Confidence*confidence +
			weights.Recency*recencyScore +
			weights.SuccessRate*successRate
		candidates[i].Score = score
	}

	sort.SliceStable(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	return applyDiversityFilter(candidates, r.cfg.TopK)
}

func applyDiversityFilter(results []storage.PatternSearchResult, topK int) []storage.PatternSearchResult {
	if len(results) <= topK {
		return results
	}

	out := make([]storage.PatternSearchResult, 0, topK)
	seen := make(map[string]struct{})
	for _, res := range results {
		if len(out) >= topK {
			break
		}
		if _, ok := seen[res.Pattern.ID]; ok {
			continue
		}
		seen[res.Pattern.ID] = struct{}{}
		out = append(out, res)
	}
	return out
}

func (r *Retriever) expandLinks(ctx context.Context, results []storage.PatternSearchResult) ([]storage.PatternSearchResult, error) {
	if r.linkStore == nil || len(results) == 0 {
		return results, nil
	}
	ids := make([]string, 0, len(results))
	for _, res := range results {
		ids = append(ids, res.Pattern.ID)
	}
	links, err := r.linkStore.FindBySourceIDs(ctx, ids, []core.LinkType{core.LinkRequires, core.LinkConflicts})
	if err != nil {
		return results, err
	}
	required := make(map[string]float64)
	conflicts := make(map[string][]string)
	for _, link := range links {
		switch link.LinkType {
		case core.LinkRequires:
			required[link.TargetPatternID] = 0.6
		case core.LinkConflicts:
			conflicts[link.SourcePatternID] = append(conflicts[link.SourcePatternID], link.TargetPatternID)
		}
	}

	existing := make(map[string]storage.PatternSearchResult, len(results))
	for _, res := range results {
		res.Conflicts = conflicts[res.Pattern.ID]
		existing[res.Pattern.ID] = res
	}

	for id, score := range required {
		if _, ok := existing[id]; ok {
			continue
		}
		pattern, err := r.store.Get(ctx, id)
		if err != nil {
			continue
		}
		existing[id] = storage.PatternSearchResult{Pattern: pattern, Score: score}
	}

	out := make([]storage.PatternSearchResult, 0, len(existing))
	for _, res := range existing {
		out = append(out, res)
	}
	return out, nil
}
