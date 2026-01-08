//go:build integration

package intentparser

import (
	"context"
	"os"
	"testing"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/retriever"
	"reasoningbank/pkg/sdk"
	"reasoningbank/pkg/storage/qdrant"
)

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

func TestAdapterRetrieveFlow(t *testing.T) {
	if os.Getenv("QDRANT_INTEGRATION") != "1" {
		t.Skip("set QDRANT_INTEGRATION=1 to run")
	}
	baseURL := os.Getenv("QDRANT_URL")
	if baseURL == "" {
		baseURL = "http://localhost:6333"
	}
	collection := os.Getenv("QDRANT_COLLECTION")
	if collection == "" {
		collection = "adapter_test_" + time.Now().Format("20060102150405")
	}

	client, err := qdrant.NewClient(baseURL)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	store, err := qdrant.NewStore(client, collection, 3)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	ctx := context.Background()
	if err := store.EnsureCollection(ctx); err != nil {
		t.Fatalf("ensure collection: %v", err)
	}

	embedder := stubEmbedder{}
	retr := retriever.New(store, embedder, retriever.Config{TopK: 1})
	service := sdk.New(store, retr)
	adapter := NewAdapter(service, DefaultDomainRegistry(), NewPatternFormatter())

	pattern := core.Pattern{
		ID:          "8f8d7f1a-0b0a-4fe7-9a3a-8e0b6f6d9939",
		Version:     1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		PatternType: core.PatternPositive,
		Domain:      "policy",
		Title:       "Seed",
		Description: "Desc",
		Reasoning:   "Reason",
		Content:     "Content",
		Vector:      core.Vector{Embedding: []float32{0.1, 0.2, 0.3}},
	}
	if err := service.StorePattern(ctx, pattern); err != nil {
		t.Fatalf("store: %v", err)
	}

	_, prompt, err := adapter.Retrieve(ctx, "test", "policy", 1)
	if err != nil {
		t.Fatalf("retrieve: %v", err)
	}
	if prompt == "" {
		t.Fatalf("expected prompt")
	}
}

var _ embedding.Provider = stubEmbedder{}
