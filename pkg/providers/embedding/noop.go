package embedding

import (
	"context"
	"errors"
)

type NoopProvider struct {
	dimensions int
}

func NewNoopProvider(dimensions int) *NoopProvider {
	if dimensions <= 0 {
		dimensions = 1536
	}
	return &NoopProvider{dimensions: dimensions}
}

func (n *NoopProvider) Embed(ctx context.Context, text string) ([]float32, error) {
	return nil, errors.New("embedding provider not configured")
}

func (n *NoopProvider) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	return nil, errors.New("embedding provider not configured")
}

func (n *NoopProvider) ModelName() string { return "noop" }

func (n *NoopProvider) Dimensions() int { return n.dimensions }

func (n *NoopProvider) MaxTokens() int { return 0 }

func (n *NoopProvider) Ping(ctx context.Context) error {
	return errors.New("embedding provider not configured")
}

func (n *NoopProvider) IsAvailable() bool { return false }
