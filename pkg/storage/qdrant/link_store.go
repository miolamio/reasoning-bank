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

type LinkStore struct {
	client         *Client
	collectionName string
}

func NewLinkStore(client *Client, collectionName string) (*LinkStore, error) {
	if collectionName == "" {
		return nil, errors.New("collection name is required")
	}
	return &LinkStore{client: client, collectionName: collectionName}, nil
}

func (s *LinkStore) EnsureCollection(ctx context.Context) error {
	path := fmt.Sprintf("/collections/%s", s.collectionName)
	var existing map[string]any
	if err := s.client.do(ctx, "GET", path, nil, &existing); err == nil {
		return nil
	}
	payload := map[string]any{
		"vectors": map[string]any{
			"size":     1,
			"distance": "Cosine",
		},
	}
	return s.client.do(ctx, "PUT", path, payload, nil)
}

func (s *LinkStore) Upsert(ctx context.Context, link core.PatternLink) error {
	if link.ID == "" {
		return errors.New("link id is required")
	}
	payload := linkToPayload(link)
	point := map[string]any{
		"id":      link.ID,
		"vector":  []float32{0.0},
		"payload": payload,
	}
	path := fmt.Sprintf("/collections/%s/points", s.collectionName)
	req := map[string]any{"points": []any{point}}
	return s.client.do(ctx, "PUT", path, req, nil)
}

func (s *LinkStore) Get(ctx context.Context, id string) (core.PatternLink, error) {
	path := fmt.Sprintf("/collections/%s/points/%s", s.collectionName, id)
	var resp struct {
		Result struct {
			ID      any            `json:"id"`
			Payload map[string]any `json:"payload"`
		} `json:"result"`
	}
	if err := s.client.do(ctx, "GET", path, nil, &resp); err != nil {
		return core.PatternLink{}, err
	}
	link := payloadToLink(resp.Result.Payload)
	link.ID = fmt.Sprintf("%v", resp.Result.ID)
	return link, nil
}

func (s *LinkStore) Delete(ctx context.Context, id string) error {
	path := fmt.Sprintf("/collections/%s/points/delete", s.collectionName)
	req := map[string]any{"points": []string{id}}
	return s.client.do(ctx, "POST", path, req, nil)
}

func (s *LinkStore) List(ctx context.Context, limit int, offset int) ([]core.PatternLink, error) {
	if limit <= 0 {
		limit = 50
	}
	path := fmt.Sprintf("/collections/%s/points/scroll", s.collectionName)
	req := map[string]any{
		"limit":        limit,
		"offset":       offset,
		"with_payload": true,
		"with_vector":  false,
	}
	var resp struct {
		Result struct {
			Points []struct {
				ID      any            `json:"id"`
				Payload map[string]any `json:"payload"`
			} `json:"points"`
		} `json:"result"`
	}
	if err := s.client.do(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	out := make([]core.PatternLink, 0, len(resp.Result.Points))
	for _, p := range resp.Result.Points {
		link := payloadToLink(p.Payload)
		link.ID = fmt.Sprintf("%v", p.ID)
		out = append(out, link)
	}
	return out, nil
}

func (s *LinkStore) FindBySourceIDs(ctx context.Context, sourceIDs []string, linkTypes []core.LinkType) ([]core.PatternLink, error) {
	if len(sourceIDs) == 0 {
		return nil, nil
	}
	path := fmt.Sprintf("/collections/%s/points/scroll", s.collectionName)
	filter := map[string]any{
		"must": []map[string]any{
			{
				"key":   "source_pattern_id",
				"match": map[string]any{"any": sourceIDs},
			},
		},
	}
	if len(linkTypes) > 0 {
		values := make([]string, 0, len(linkTypes))
		for _, lt := range linkTypes {
			values = append(values, string(lt))
		}
		filter["must"] = append(filter["must"].([]map[string]any), map[string]any{
			"key":   "link_type",
			"match": map[string]any{"any": values},
		})
	}

	req := map[string]any{
		"limit":        100,
		"with_payload": true,
		"with_vector":  false,
		"filter":       filter,
	}
	var resp struct {
		Result struct {
			Points []struct {
				ID      any            `json:"id"`
				Payload map[string]any `json:"payload"`
			} `json:"points"`
		} `json:"result"`
	}
	if err := s.client.do(ctx, "POST", path, req, &resp); err != nil {
		return nil, err
	}
	out := make([]core.PatternLink, 0, len(resp.Result.Points))
	for _, p := range resp.Result.Points {
		link := payloadToLink(p.Payload)
		link.ID = fmt.Sprintf("%v", p.ID)
		out = append(out, link)
	}
	return out, nil
}

func linkToPayload(link core.PatternLink) map[string]any {
	return map[string]any{
		"source_pattern_id": link.SourcePatternID,
		"target_pattern_id": link.TargetPatternID,
		"link_type":         string(link.LinkType),
		"strength":          link.Strength,
		"metadata":          link.Metadata,
		"updated_at":        time.Now().Format(time.RFC3339Nano),
	}
}

func payloadToLink(payload map[string]any) core.PatternLink {
	var link core.PatternLink
	data, _ := json.Marshal(payload)
	_ = json.Unmarshal(data, &link)
	return link
}

var _ storage.PatternLinkStore = (*LinkStore)(nil)
