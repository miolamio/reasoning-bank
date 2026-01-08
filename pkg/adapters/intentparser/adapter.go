package intentparser

import (
	"context"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/retriever"
	"reasoningbank/pkg/sdk"
)

type Adapter struct {
	service   *sdk.Service
	registry  *DomainRegistry
	formatter *PatternFormatter
}

func NewAdapter(service *sdk.Service, registry *DomainRegistry, formatter *PatternFormatter) *Adapter {
	if registry == nil {
		registry = DefaultDomainRegistry()
	}
	if formatter == nil {
		formatter = NewPatternFormatter()
	}
	return &Adapter{service: service, registry: registry, formatter: formatter}
}

func (a *Adapter) Retrieve(ctx context.Context, query string, domain string, topK int) ([]core.Pattern, string, error) {
	filter := core.PatternFilter{Domain: domain}
	results, err := a.service.RetrievePatterns(ctx, query, filter)
	if err != nil {
		return nil, "", err
	}
	patterns := make([]core.Pattern, 0, len(results))
	for _, item := range results {
		patterns = append(patterns, item.Pattern)
	}
	prompt := a.formatter.Format(patterns, FormatOptions{Mode: FormatFull})
	return patterns, prompt, nil
}

func (a *Adapter) ListDomains() []DomainConfig {
	out := make([]DomainConfig, 0, len(a.registry.Domains))
	for _, d := range a.registry.Domains {
		out = append(out, d)
	}
	return out
}

func (a *Adapter) BuildRetrievalConfig(topK int) retriever.Config {
	return retriever.Config{TopK: topK}
}
