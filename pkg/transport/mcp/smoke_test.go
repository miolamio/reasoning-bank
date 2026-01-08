package mcp

import (
	"bytes"
	"context"
	"encoding/json"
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
	return core.Pattern{}, nil
}
func (m *memStore) Delete(ctx context.Context, id string) error { return nil }
func (m *memStore) List(ctx context.Context, limit int, offset int) ([]core.Pattern, error) {
	return nil, nil
}
func (m *memStore) Search(ctx context.Context, vector []float32, filter core.PatternFilter, topK int) ([]storage.PatternSearchResult, error) {
	return []storage.PatternSearchResult{}, nil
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

func TestMCPSmokeInitialize(t *testing.T) {
	store := newMemStore()
	retr := retriever.New(store, stubEmbedder{}, retriever.Config{})
	service := sdk.New(store, retr)
	server := NewServer(service, stubEmbedder{}, nil)

	req := map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize"}
	data, _ := json.Marshal(req)
	input := bytes.NewBuffer(append(data, '\n'))
	output := &bytes.Buffer{}

	err := server.Serve(context.Background(), input, output)
	if err != nil {
		t.Fatalf("serve: %v", err)
	}
	if output.Len() == 0 {
		t.Fatalf("expected output")
	}
}
