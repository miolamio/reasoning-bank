package retriever

import (
	"context"
	"testing"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/storage"
)

type stubStore struct {
	patterns map[string]core.Pattern
	results  []storage.PatternSearchResult
}

func (s stubStore) Upsert(ctx context.Context, pattern core.Pattern) error { return nil }
func (s stubStore) Get(ctx context.Context, id string) (core.Pattern, error) {
	return s.patterns[id], nil
}
func (s stubStore) Delete(ctx context.Context, id string) error { return nil }
func (s stubStore) List(ctx context.Context, limit int, offset int) ([]core.Pattern, error) {
	return nil, nil
}
func (s stubStore) Search(ctx context.Context, vector []float32, filter core.PatternFilter, topK int) ([]storage.PatternSearchResult, error) {
	return s.results, nil
}

type stubLinkStore struct {
	links []core.PatternLink
}

func (s stubLinkStore) Upsert(ctx context.Context, link core.PatternLink) error { return nil }
func (s stubLinkStore) Get(ctx context.Context, id string) (core.PatternLink, error) {
	return core.PatternLink{}, nil
}
func (s stubLinkStore) Delete(ctx context.Context, id string) error { return nil }
func (s stubLinkStore) List(ctx context.Context, limit int, offset int) ([]core.PatternLink, error) {
	return s.links, nil
}
func (s stubLinkStore) FindBySourceIDs(ctx context.Context, sourceIDs []string, linkTypes []core.LinkType) ([]core.PatternLink, error) {
	return s.links, nil
}

type stubEmbedder struct{}

func (s stubEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{0.1}, nil
}
func (s stubEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	return [][]float32{{0.1}}, nil
}
func (s stubEmbedder) ModelName() string              { return "stub" }
func (s stubEmbedder) Dimensions() int                { return 1 }
func (s stubEmbedder) MaxTokens() int                 { return 0 }
func (s stubEmbedder) Ping(ctx context.Context) error { return nil }
func (s stubEmbedder) IsAvailable() bool              { return true }

func TestLinkExpansionAddsRequiredAndConflicts(t *testing.T) {
	base := core.Pattern{ID: "p1", Title: "P1"}
	required := core.Pattern{ID: "p2", Title: "P2"}
	store := stubStore{
		patterns: map[string]core.Pattern{"p2": required},
		results:  []storage.PatternSearchResult{{Pattern: base, Score: 0.9}},
	}
	links := []core.PatternLink{
		{ID: "l1", SourcePatternID: "p1", TargetPatternID: "p2", LinkType: core.LinkRequires},
		{ID: "l2", SourcePatternID: "p1", TargetPatternID: "p3", LinkType: core.LinkConflicts},
	}
	linkStore := stubLinkStore{links: links}

	retr := NewWithLinks(store, linkStore, stubEmbedder{}, Config{})
	results, err := retr.Retrieve(context.Background(), "q", core.PatternFilter{})
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if len(results[0].Conflicts) == 0 {
		t.Fatalf("expected conflicts on base result")
	}
}
