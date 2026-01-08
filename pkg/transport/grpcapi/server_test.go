package grpcapi

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/test/bufconn"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/retriever"
	"reasoningbank/pkg/sdk"
	"reasoningbank/pkg/storage"
	pb "reasoningbank/pkg/transport/grpcapi/pb/proto/reasoningbank/v1"
)

const bufSize = 1024 * 1024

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

func TestStorePatternRequiresAuth(t *testing.T) {
	listener := bufconn.Listen(bufSize)
	store := newMemStore()
	retr := retriever.New(store, stubEmbedder{}, retriever.Config{})
	service := sdk.New(store, retr)
	server := NewServer(service, stubEmbedder{}, "secret")

	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(UnaryAPIKeyInterceptor("secret")))
	pb.RegisterReasoningBankServer(grpcServer, server)

	go func() {
		_ = grpcServer.Serve(listener)
	}()

	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(func(ctx context.Context, s string) (net.Conn, error) {
		return listener.Dial()
	}), grpc.WithInsecure())
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer conn.Close()

	client := pb.NewReasoningBankClient(conn)
	_, err = client.StorePattern(ctx, &pb.StorePatternRequest{Pattern: &pb.Pattern{Title: "t"}})
	if err == nil {
		t.Fatalf("expected auth error")
	}

	ctx = metadata.AppendToOutgoingContext(ctx, "x-api-key", "secret")
	resp, err := client.StorePattern(ctx, &pb.StorePatternRequest{Pattern: &pb.Pattern{Title: "t", Description: "d", Reasoning: "r", Content: "c", Domain: "policy"}})
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	if resp.Pattern.Id == "" {
		t.Fatalf("expected id")
	}
}
