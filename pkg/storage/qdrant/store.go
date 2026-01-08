package qdrant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/storage"
)

type Store struct {
	client         *Client
	collectionName string
	vectorSize     int
}

func NewStore(client *Client, collectionName string, vectorSize int) (*Store, error) {
	if collectionName == "" {
		return nil, errors.New("collection name is required")
	}
	if vectorSize <= 0 {
		return nil, errors.New("vector size must be > 0")
	}
	return &Store{client: client, collectionName: collectionName, vectorSize: vectorSize}, nil
}

func (s *Store) EnsureCollection(ctx context.Context) error {
	path := fmt.Sprintf("/collections/%s", s.collectionName)
	var existing map[string]any
	err := s.client.do(ctx, "GET", path, nil, &existing)
	if err == nil {
		return nil
	}
	payload := map[string]any{
		"vectors": map[string]any{
			"size":     s.vectorSize,
			"distance": "Cosine",
		},
	}
	return s.client.do(ctx, "PUT", path, payload, nil)
}

func (s *Store) Upsert(ctx context.Context, pattern core.Pattern) error {
	if pattern.ID == "" {
		return errors.New("pattern id is required")
	}
	if len(pattern.Vector.Embedding) == 0 {
		return errors.New("pattern embedding is required")
	}
	payload := patternToPayload(pattern)

	point := map[string]any{
		"id":      pattern.ID,
		"vector":  pattern.Vector.Embedding,
		"payload": payload,
	}

	req := map[string]any{
		"points": []any{point},
	}
	path := fmt.Sprintf("/collections/%s/points", s.collectionName)
	return s.client.do(ctx, "PUT", path, req, nil)
}

func (s *Store) Get(ctx context.Context, id string) (core.Pattern, error) {
	path := fmt.Sprintf("/collections/%s/points/%s", s.collectionName, id)
	var resp struct {
		Result struct {
			ID      any            `json:"id"`
			Payload map[string]any `json:"payload"`
			Vector  []float32      `json:"vector"`
		} `json:"result"`
	}
	if err := s.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return core.Pattern{}, err
	}
	pattern := payloadToPattern(resp.Result.Payload)
	pattern.ID = fmt.Sprintf("%v", resp.Result.ID)
	pattern.Vector.Embedding = resp.Result.Vector
	return pattern, nil
}

func (s *Store) Delete(ctx context.Context, id string) error {
	path := fmt.Sprintf("/collections/%s/points/delete", s.collectionName)
	req := map[string]any{"points": []string{id}}
	return s.client.do(ctx, "POST", path, req, nil)
}

func (s *Store) List(ctx context.Context, limit int, offset int) ([]core.Pattern, error) {
	if limit <= 0 {
		limit = 50
	}
	path := fmt.Sprintf("/collections/%s/points/scroll", s.collectionName)
	req := map[string]any{
		"limit":        limit,
		"offset":       offset,
		"with_payload": true,
		"with_vector":  true,
	}
	var resp struct {
		Result struct {
			Points []struct {
				ID      any            `json:"id"`
				Payload map[string]any `json:"payload"`
				Vector  []float32      `json:"vector"`
			} `json:"points"`
		} `json:"result"`
	}
	if err := s.client.do(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	out := make([]core.Pattern, 0, len(resp.Result.Points))
	for _, p := range resp.Result.Points {
		pattern := payloadToPattern(p.Payload)
		pattern.ID = fmt.Sprintf("%v", p.ID)
		pattern.Vector.Embedding = p.Vector
		out = append(out, pattern)
	}
	return out, nil
}

func (s *Store) Search(ctx context.Context, vector []float32, filter core.PatternFilter, topK int) ([]storage.PatternSearchResult, error) {
	if topK <= 0 {
		topK = 5
	}
	path := fmt.Sprintf("/collections/%s/points/search", s.collectionName)
	req := map[string]any{
		"vector":       vector,
		"limit":        topK,
		"with_payload": true,
		"with_vector":  true,
	}
	if f := buildFilter(filter); f != nil {
		req["filter"] = f
	}
	var resp struct {
		Result []struct {
			ID      any            `json:"id"`
			Payload map[string]any `json:"payload"`
			Vector  []float32      `json:"vector"`
			Score   float64        `json:"score"`
		} `json:"result"`
	}
	if err := s.client.do(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	out := make([]storage.PatternSearchResult, 0, len(resp.Result))
	for _, item := range resp.Result {
		pattern := payloadToPattern(item.Payload)
		pattern.ID = fmt.Sprintf("%v", item.ID)
		pattern.Vector.Embedding = item.Vector
		out = append(out, storage.PatternSearchResult{Pattern: pattern, Score: item.Score})
	}
	return out, nil
}

func buildFilter(filter core.PatternFilter) map[string]any {
	must := make([]map[string]any, 0)
	if filter.Domain != "" {
		must = append(must, map[string]any{
			"key":   "domain",
			"match": map[string]any{"value": filter.Domain},
		})
	}
	if len(filter.PatternTypes) > 0 {
		values := make([]string, 0, len(filter.PatternTypes))
		for _, v := range filter.PatternTypes {
			values = append(values, string(v))
		}
		must = append(must, map[string]any{
			"key":   "pattern_type",
			"match": map[string]any{"any": values},
		})
	}
	if len(filter.Tags) > 0 {
		must = append(must, map[string]any{
			"key":   "tags",
			"match": map[string]any{"any": filter.Tags},
		})
	}
	if len(must) == 0 {
		return nil
	}
	return map[string]any{"must": must}
}

func patternToPayload(p core.Pattern) map[string]any {
	payload := map[string]any{
		"version":      p.Version,
		"created_at":   p.CreatedAt.Format(time.RFC3339Nano),
		"updated_at":   p.UpdatedAt.Format(time.RFC3339Nano),
		"pattern_type": string(p.PatternType),
		"domain":       p.Domain,
		"tags":         p.Tags,
		"title":        p.Title,
		"description":  p.Description,
		"reasoning":    p.Reasoning,
		"content":      p.Content,
		"examples":     p.Examples,
		"trigger":      p.Trigger,
		"metrics":      p.Metrics,
		"source":       p.Source,
		"vector_meta": map[string]any{
			"embedding_model": p.Vector.EmbeddingModel,
		},
	}
	return payload
}

func payloadToPattern(payload map[string]any) core.Pattern {
	var pattern core.Pattern
	data, _ := json.Marshal(payload)
	_ = json.Unmarshal(data, &pattern)
	return pattern
}
