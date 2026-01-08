package embedding

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"
)

type OpenAIConfig struct {
	APIKey         string
	BaseURL        string
	Model          string
	Timeout        time.Duration
	MaxInputTokens int
	Dimensions     int
	HTTPClient     *http.Client
}

type OpenAIProvider struct {
	client    *http.Client
	cfg       OpenAIConfig
	baseURL   string
	available bool
}

func NewOpenAIProvider(cfg OpenAIConfig) (*OpenAIProvider, error) {
	if cfg.APIKey == "" {
		return nil, errors.New("openai api key is required")
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = "https://api.openai.com/v1"
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	if cfg.Model == "" {
		cfg.Model = "text-embedding-3-small"
	}
	if cfg.Dimensions == 0 {
		cfg.Dimensions = 1536
	}

	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}
	return &OpenAIProvider{
		client:    client,
		cfg:       cfg,
		baseURL:   baseURL,
		available: true,
	}, nil
}

func (p *OpenAIProvider) Embed(ctx context.Context, text string) ([]float32, error) {
	resp, err := p.embed(ctx, []string{text})
	if err != nil {
		return nil, err
	}
	if len(resp) == 0 {
		return nil, errors.New("no embedding returned")
	}
	return resp[0], nil
}

func (p *OpenAIProvider) EmbedBatch(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	return p.embed(ctx, texts)
}

func (p *OpenAIProvider) ModelName() string { return p.cfg.Model }

func (p *OpenAIProvider) Dimensions() int { return p.cfg.Dimensions }

func (p *OpenAIProvider) MaxTokens() int { return p.cfg.MaxInputTokens }

func (p *OpenAIProvider) Ping(ctx context.Context) error {
	// Cheap ping: hit models endpoint.
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/models", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	resp, err := p.client.Do(req)
	if err != nil {
		p.available = false
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		p.available = false
		return fmt.Errorf("openai ping failed: status %d", resp.StatusCode)
	}
	p.available = true
	return nil
}

func (p *OpenAIProvider) IsAvailable() bool { return p.available }

type openaiEmbeddingRequest struct {
	Input []string `json:"input"`
	Model string   `json:"model"`
}

type openaiEmbeddingResponse struct {
	Data []struct {
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

func (p *OpenAIProvider) embed(ctx context.Context, texts []string) ([][]float32, error) {
	payload := openaiEmbeddingRequest{Input: texts, Model: p.cfg.Model}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		p.available = false
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		p.available = false
		return nil, fmt.Errorf("openai embeddings failed: status %d", resp.StatusCode)
	}

	var decoded openaiEmbeddingResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return nil, err
	}
	if len(decoded.Data) == 0 {
		return nil, errors.New("empty embedding response")
	}
	out := make([][]float32, 0, len(decoded.Data))
	for _, item := range decoded.Data {
		out = append(out, item.Embedding)
	}
	return out, nil
}
