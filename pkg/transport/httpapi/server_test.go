package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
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

type stubEmbedder struct{}

func (s stubEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	return []float32{0.1, 0.2, 0.3}, nil
}
func (s stubEmbedder) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	out := make([][]float32, 0, len(texts))
	for range texts {
		out = append(out, []float32{0.1, 0.2, 0.3})
	}
	return out, nil
}
func (s stubEmbedder) ModelName() string              { return "stub" }
func (s stubEmbedder) Dimensions() int                { return 3 }
func (s stubEmbedder) MaxTokens() int                 { return 8192 }
func (s stubEmbedder) Ping(ctx context.Context) error { return nil }
func (s stubEmbedder) IsAvailable() bool              { return true }

func TestCreatePattern(t *testing.T) {
	store := newMemStore()
	retr := retriever.New(store, stubEmbedder{}, retriever.Config{})
	service := sdk.New(store, retr)
	server := New(service, stubEmbedder{}, Config{})

	pattern := core.Pattern{
		Title:       "title",
		Description: "desc",
		Reasoning:   "reason",
		Content:     "content",
		Domain:      "policy",
		PatternType: core.PatternPositive,
	}
	body, _ := json.Marshal(pattern)
	req := httptest.NewRequest(http.MethodPost, "/v1/patterns", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", rec.Code)
	}
	var stored core.Pattern
	if err := json.NewDecoder(rec.Body).Decode(&stored); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if stored.ID == "" {
		t.Fatalf("expected id to be set")
	}
	if len(stored.Vector.Embedding) == 0 {
		t.Fatalf("expected embedding")
	}
}

func TestAuth(t *testing.T) {
	store := newMemStore()
	retr := retriever.New(store, stubEmbedder{}, retriever.Config{})
	service := sdk.New(store, retr)
	server := New(service, stubEmbedder{}, Config{APIKey: "secret"})

	req := httptest.NewRequest(http.MethodGet, "/v1/patterns", nil)
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestFeedbackUpdatesMetrics(t *testing.T) {
	store := newMemStore()
	retr := retriever.New(store, stubEmbedder{}, retriever.Config{})
	service := sdk.New(store, retr)
	server := New(service, stubEmbedder{}, Config{})

	pattern := core.Pattern{
		ID:          "pat-1",
		Title:       "title",
		Description: "desc",
		Domain:      "policy",
		PatternType: core.PatternPositive,
		Metrics: core.Metrics{
			Confidence:   0.7,
			SuccessCount: 1,
		},
	}
	if err := store.Upsert(context.Background(), pattern); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	body := map[string]any{
		"pattern_id": "pat-1",
		"outcome":    "success",
	}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/v1/feedback", bytes.NewReader(data))
	rec := httptest.NewRecorder()

	server.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var updated core.Pattern
	if err := json.NewDecoder(rec.Body).Decode(&updated); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if updated.Metrics.SuccessCount != 2 {
		t.Fatalf("expected success_count 2, got %d", updated.Metrics.SuccessCount)
	}
	if updated.Metrics.Confidence <= 0.7 {
		t.Fatalf("expected confidence to increase")
	}
	if updated.Metrics.UsageCount == 0 {
		t.Fatalf("expected usage_count to increment")
	}
}
