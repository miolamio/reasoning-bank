//go:build integration

package qdrant

import (
	"context"
	"os"
	"testing"
	"time"

	"reasoningbank/pkg/core"
)

func TestStoreCRUDAndSearch(t *testing.T) {
	if os.Getenv("QDRANT_INTEGRATION") != "1" {
		t.Skip("set QDRANT_INTEGRATION=1 to run")
	}
	baseURL := os.Getenv("QDRANT_URL")
	if baseURL == "" {
		baseURL = "http://localhost:6333"
	}
	collection := os.Getenv("QDRANT_COLLECTION")
	if collection == "" {
		collection = "reasoningbank_test_" + time.Now().Format("20060102150405")
	}

	client, err := NewClient(baseURL)
	if err != nil {
		t.Fatalf("new client: %v", err)
	}
	store, err := NewStore(client, collection, 3)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	ctx := context.Background()
	if err := store.EnsureCollection(ctx); err != nil {
		t.Fatalf("ensure collection: %v", err)
	}

	pattern := core.Pattern{
		ID:          "6b1a36f2-84ef-4a55-9d76-14c3e9c4b8da",
		Version:     1,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
		PatternType: core.PatternPositive,
		Domain:      "policy",
		Title:       "test",
		Description: "desc",
		Reasoning:   "reason",
		Content:     "content",
		Vector:      core.Vector{Embedding: []float32{0.1, 0.2, 0.3}},
	}

	if err := store.Upsert(ctx, pattern); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	got, err := store.Get(ctx, pattern.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != pattern.ID {
		t.Fatalf("expected id %s, got %s", pattern.ID, got.ID)
	}

	results, err := store.Search(ctx, []float32{0.1, 0.2, 0.3}, core.PatternFilter{Domain: "policy"}, 3)
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(results) == 0 {
		t.Fatalf("expected search results")
	}

	if err := store.Delete(ctx, pattern.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
}
