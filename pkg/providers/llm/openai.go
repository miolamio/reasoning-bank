package llm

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
	APIKey     string
	BaseURL    string
	Model      string
	Timeout    time.Duration
	MaxTokens  int
	HTTPClient *http.Client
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
	if cfg.Model == "" {
		cfg.Model = "gpt-4.1-mini"
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 512
	}
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	client := cfg.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: timeout}
	}

	return &OpenAIProvider{client: client, cfg: cfg, baseURL: baseURL, available: true}, nil
}

func (p *OpenAIProvider) Complete(ctx context.Context, prompt string) (string, error) {
	return p.complete(ctx, prompt, "")
}

func (p *OpenAIProvider) CompleteWithSchema(ctx context.Context, prompt string, schema string) (string, error) {
	return p.complete(ctx, prompt, schema)
}

func (p *OpenAIProvider) ModelName() string { return p.cfg.Model }

func (p *OpenAIProvider) MaxContextTokens() int { return 0 }

func (p *OpenAIProvider) SupportsStructuredOutput() bool { return true }

func (p *OpenAIProvider) SupportsStreaming() bool { return false }

func (p *OpenAIProvider) Ping(ctx context.Context) error {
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

type openaiChatRequest struct {
	Model          string              `json:"model"`
	Messages       []openaiChatMessage `json:"messages"`
	MaxTokens      int                 `json:"max_tokens,omitempty"`
	Temperature    float64             `json:"temperature,omitempty"`
	ResponseFormat any                 `json:"response_format,omitempty"`
}

type openaiChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type openaiChatResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

func (p *OpenAIProvider) complete(ctx context.Context, prompt string, schema string) (string, error) {
	payload := openaiChatRequest{
		Model: p.cfg.Model,
		Messages: []openaiChatMessage{
			{Role: "system", Content: "Return JSON only."},
			{Role: "user", Content: prompt},
		},
		MaxTokens: p.cfg.MaxTokens,
	}
	if schema != "" {
		payload.ResponseFormat = map[string]string{"type": "json_object"}
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+p.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := p.client.Do(req)
	if err != nil {
		p.available = false
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		p.available = false
		return "", fmt.Errorf("openai chat failed: status %d", resp.StatusCode)
	}
	var decoded openaiChatResponse
	if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
		return "", err
	}
	if len(decoded.Choices) == 0 {
		return "", errors.New("empty chat response")
	}
	return decoded.Choices[0].Message.Content, nil
}
