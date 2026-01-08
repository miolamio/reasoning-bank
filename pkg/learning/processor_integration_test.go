//go:build integration

package learning

import (
	"context"
	"os"
	"testing"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/storage/qdrant"
)

type stubExtractorLLM struct{}

type stubEmbedder struct{}

func (s stubExtractorLLM) Extract(ctx context.Context, input ExtractorInput) ([]PatternCandidate, error) {
	return []PatternCandidate{
		{
			Title:       "Test pattern",
			Description: "Desc",
			Reasoning:   "Reason",
			Content:     "Content",
			Keywords:    []string{"k1"},
			PatternType: core.PatternPositive,
			Domain:      "policy",
		},
	}, nil
}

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

func TestProcessorExtractAndMerge(t *testing.T) {
	if os.Getenv("QDRANT_INTEGRATION") != "1" {
		t.Skip("set QDRANT_INTEGRATION=1 to run")
	}
	baseURL := os.Getenv("QDRANT_URL")
	if baseURL == "" {
		baseURL = "http://localhost:6333"
	}
	collection := os.Getenv("QDRANT_COLLECTION")
	if collection == "" {
		collection = "learning_test_" + time.Now().Format("20060102150405")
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

	llm := stubExtractorLLM{}
	extractor := NewExtractor(llm, stubEmbedder{})
	processor := NewProcessor(store, extractor, ProcessorConfig{SimilarityThreshold: 0.9})

	input := ExtractorInput{
		Trajectory: core.Trajectory{ID: "t1", Query: "q"},
		Outcome:    core.OutcomeSuccess,
		Domain:     "policy",
	}
	patterns, err := processor.Process(ctx, input)
	if err != nil {
		t.Fatalf("process: %v", err)
	}
	if len(patterns) != 1 {
		t.Fatalf("expected 1 pattern, got %d", len(patterns))
	}
	if patterns[0].Vector.Embedding == nil {
		t.Fatalf("expected embedding")
	}
}

var _ embedding.Provider = stubEmbedder{}
