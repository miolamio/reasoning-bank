package links

import (
	"context"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/storage"
)

type Manager struct {
	store storage.PatternLinkStore
}

func NewManager(store storage.PatternLinkStore) *Manager {
	return &Manager{store: store}
}

func (m *Manager) Upsert(ctx context.Context, link core.PatternLink) error {
	return m.store.Upsert(ctx, link)
}

func (m *Manager) Get(ctx context.Context, id string) (core.PatternLink, error) {
	return m.store.Get(ctx, id)
}

func (m *Manager) Delete(ctx context.Context, id string) error {
	return m.store.Delete(ctx, id)
}

func (m *Manager) List(ctx context.Context, limit int, offset int) ([]core.PatternLink, error) {
	return m.store.List(ctx, limit, offset)
}

func (m *Manager) FindBySourceIDs(ctx context.Context, sourceIDs []string, linkTypes []core.LinkType) ([]core.PatternLink, error) {
	return m.store.FindBySourceIDs(ctx, sourceIDs, linkTypes)
}
