package storage

import (
	"context"

	"reasoningbank/pkg/core"
)

type PatternLinkStore interface {
	Upsert(ctx context.Context, link core.PatternLink) error
	Get(ctx context.Context, id string) (core.PatternLink, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, limit int, offset int) ([]core.PatternLink, error)
	FindBySourceIDs(ctx context.Context, sourceIDs []string, linkTypes []core.LinkType) ([]core.PatternLink, error)
}
