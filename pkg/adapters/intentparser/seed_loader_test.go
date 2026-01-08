package intentparser

import (
	"context"
	"os"
	"testing"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/retriever"
	"reasoningbank/pkg/sdk"
	"reasoningbank/pkg/storage"
)

type memStore struct {
	items map[string]core.Pattern
}

func newMemStore() *memStore {
	return &memStore{items: map[string]core.Pattern{}}
}

func (m *memStore) Upsert(ctx context.Context, pattern core.Pattern) error {
	m.items[pattern.ID] = pattern
	return nil
}

func (m *memStore) Get(ctx context.Context, id string) (core.Pattern, error) {
	p, ok := m.items[id]
	if !ok {
		return core.Pattern{}, errNotFound{}
	}
	return p, nil
}

func (m *memStore) Delete(ctx context.Context, id string) error {
	delete(m.items, id)
	return nil
}

func (m *memStore) List(ctx context.Context, limit int, offset int) ([]core.Pattern, error) {
	out := make([]core.Pattern, 0, len(m.items))
	for _, p := range m.items {
		out = append(out, p)
	}
	return out, nil
}

func (m *memStore) Search(ctx context.Context, vector []float32, filter core.PatternFilter, topK int) ([]storage.PatternSearchResult, error) {
	return []storage.PatternSearchResult{}, nil
}

type errNotFound struct{}

func (errNotFound) Error() string { return "not_found" }

type stubSeedEmbedder struct{}

func (s stubSeedEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{0.1, 0.2, 0.3}, nil
}
func (s stubSeedEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for range texts {
		out = append(out, []float32{0.1, 0.2, 0.3})
	}
	return out, nil
}
func (s stubSeedEmbedder) ModelName() string              { return "stub" }
func (s stubSeedEmbedder) Dimensions() int                { return 3 }
func (s stubSeedEmbedder) MaxTokens() int                 { return 8192 }
func (s stubSeedEmbedder) Ping(ctx context.Context) error { return nil }
func (s stubSeedEmbedder) IsAvailable() bool              { return true }

func TestSeedLoader(t *testing.T) {
	store := newMemStore()
	retr := retriever.New(store, stubSeedEmbedder{}, retriever.Config{})
	service := sdk.New(store, retr)
	loader := NewSeedLoader(service, stubSeedEmbedder{})

	file, err := os.CreateTemp(t.TempDir(), "seeds-*.yaml")
	if err != nil {
		t.Fatalf("temp: %v", err)
	}
	data := `- id: "seed-1"
  version: 1
  pattern_type: "positive"
  domain: "policy"
  title: "Seed"
  description: "Desc"
  reasoning: "Reason"
  content: "Content"`
	if _, err := file.WriteString(data); err != nil {
		t.Fatalf("write: %v", err)
	}
	file.Close()

	seeds, err := loader.LoadSeeds(context.Background(), file.Name())
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if len(seeds) != 1 {
		t.Fatalf("expected 1 seed")
	}
}
