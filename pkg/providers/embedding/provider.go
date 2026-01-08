package embedding

import "context"

type Provider interface {
	Embed(ctx context.Context, text string) ([]float32, error)
	EmbedBatch(ctx context.Context, texts []string) ([][]float32, error)
	ModelName() string
	Dimensions() int
	MaxTokens() int
	Ping(ctx context.Context) error
	IsAvailable() bool
}
