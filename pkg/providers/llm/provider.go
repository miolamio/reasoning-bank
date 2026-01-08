package llm

import "context"

type Provider interface {
	Complete(ctx context.Context, prompt string) (string, error)
	CompleteWithSchema(ctx context.Context, prompt string, schema string) (string, error)
	ModelName() string
	MaxContextTokens() int
	SupportsStructuredOutput() bool
	SupportsStreaming() bool
	Ping(ctx context.Context) error
	IsAvailable() bool
}
