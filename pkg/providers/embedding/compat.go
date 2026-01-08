package embedding

import (
	"errors"
	"time"
)

// OpenAICompatibleConfig supports OpenAI-compatible embedding APIs.
type OpenAICompatibleConfig struct {
	APIKey         string
	BaseURL        string
	Model          string
	Timeout        time.Duration
	MaxInputTokens int
	Dimensions     int
}

// NewAllLAMProvider creates an OpenAI-compatible provider for AllLAM.
func NewAllLAMProvider(cfg OpenAICompatibleConfig) (*OpenAIProvider, error) {
	if cfg.BaseURL == "" {
		return nil, errors.New("alllam base url is required")
	}
	// Reuse OpenAI provider implementation with custom base URL/model.
	openaiCfg := OpenAIConfig{
		APIKey:         cfg.APIKey,
		BaseURL:        cfg.BaseURL,
		Model:          cfg.Model,
		Timeout:        cfg.Timeout,
		MaxInputTokens: cfg.MaxInputTokens,
		Dimensions:     cfg.Dimensions,
	}
	return NewOpenAIProvider(openaiCfg)
}
