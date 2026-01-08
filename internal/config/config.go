package config

import (
	"os"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Storage   StorageConfig   `yaml:"storage"`
	Embedding EmbeddingConfig `yaml:"embedding"`
	Retrieval RetrievalConfig `yaml:"retrieval"`
	Metrics   MetricsConfig   `yaml:"metrics"`
	API       APIConfig       `yaml:"api"`
	GRPC      GRPCConfig      `yaml:"grpc"`
	LLM       LLMConfig       `yaml:"llm"`
	MCP       MCPConfig       `yaml:"mcp"`
}

type StorageConfig struct {
	QdrantURL          string `yaml:"qdrant_url"`
	CollectionName     string `yaml:"collection_name"`
	LinkCollectionName string `yaml:"link_collection_name"`
}

type EmbeddingConfig struct {
	OpenAI OpenAIEmbeddingConfig `yaml:"openai"`
	AllLAM AllLAMEmbeddingConfig `yaml:"alllam"`
}

type OpenAIEmbeddingConfig struct {
	APIKey     string `yaml:"api_key"`
	BaseURL    string `yaml:"base_url"`
	Model      string `yaml:"model"`
	Dimensions int    `yaml:"dimensions"`
}

type AllLAMEmbeddingConfig struct {
	APIKey     string `yaml:"api_key"`
	BaseURL    string `yaml:"base_url"`
	Model      string `yaml:"model"`
	Dimensions int    `yaml:"dimensions"`
}

type RetrievalConfig struct {
	TopK        int              `yaml:"top_k"`
	Weights     RetrievalWeights `yaml:"weights"`
	RecencyDays int              `yaml:"recency_days"`
}

type RetrievalWeights struct {
	Similarity  float64 `yaml:"similarity"`
	Confidence  float64 `yaml:"confidence"`
	Recency     float64 `yaml:"recency"`
	SuccessRate float64 `yaml:"success_rate"`
}

type MetricsConfig struct {
	Enabled bool   `yaml:"enabled"`
	Address string `yaml:"address"`
}

type APIConfig struct {
	Address string `yaml:"address"`
	APIKey  string `yaml:"api_key"`
}

type GRPCConfig struct {
	Enabled bool   `yaml:"enabled"`
	Address string `yaml:"address"`
}

type LLMConfig struct {
	OpenAI LLMOpenAIConfig `yaml:"openai"`
}

type LLMOpenAIConfig struct {
	APIKey    string `yaml:"api_key"`
	BaseURL   string `yaml:"base_url"`
	Model     string `yaml:"model"`
	MaxTokens int    `yaml:"max_tokens"`
}

type MCPConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Transport string `yaml:"transport"`
	Name      string `yaml:"name"`
	Version   string `yaml:"version"`
}

func Load(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, err
	}
	applyEnvOverrides(&cfg)
	return cfg, nil
}

func applyEnvOverrides(cfg *Config) {
	if v := os.Getenv("RB_STORAGE_QDRANT_URL"); v != "" {
		cfg.Storage.QdrantURL = v
	}
	if v := os.Getenv("RB_STORAGE_COLLECTION"); v != "" {
		cfg.Storage.CollectionName = v
	}
	if v := os.Getenv("RB_STORAGE_LINK_COLLECTION"); v != "" {
		cfg.Storage.LinkCollectionName = v
	}

	if v := os.Getenv("RB_EMBEDDING_OPENAI_API_KEY"); v != "" {
		cfg.Embedding.OpenAI.APIKey = v
	}
	if v := os.Getenv("RB_EMBEDDING_OPENAI_BASE_URL"); v != "" {
		cfg.Embedding.OpenAI.BaseURL = v
	}
	if v := os.Getenv("RB_EMBEDDING_OPENAI_MODEL"); v != "" {
		cfg.Embedding.OpenAI.Model = v
	}
	if v := os.Getenv("RB_EMBEDDING_OPENAI_DIMENSIONS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Embedding.OpenAI.Dimensions = n
		}
	}

	if v := os.Getenv("RB_EMBEDDING_ALLLAM_API_KEY"); v != "" {
		cfg.Embedding.AllLAM.APIKey = v
	}
	if v := os.Getenv("RB_EMBEDDING_ALLLAM_BASE_URL"); v != "" {
		cfg.Embedding.AllLAM.BaseURL = v
	}
	if v := os.Getenv("RB_EMBEDDING_ALLLAM_MODEL"); v != "" {
		cfg.Embedding.AllLAM.Model = v
	}
	if v := os.Getenv("RB_EMBEDDING_ALLLAM_DIMENSIONS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Embedding.AllLAM.Dimensions = n
		}
	}

	if v := os.Getenv("RB_RETRIEVAL_TOP_K"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Retrieval.TopK = n
		}
	}
	if v := os.Getenv("RB_RETRIEVAL_RECENCY_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.Retrieval.RecencyDays = n
		}
	}

	if v := os.Getenv("RB_RETRIEVAL_WEIGHTS"); v != "" {
		parts := strings.Split(v, ",")
		if len(parts) == 4 {
			if f, err := strconv.ParseFloat(parts[0], 64); err == nil {
				cfg.Retrieval.Weights.Similarity = f
			}
			if f, err := strconv.ParseFloat(parts[1], 64); err == nil {
				cfg.Retrieval.Weights.Confidence = f
			}
			if f, err := strconv.ParseFloat(parts[2], 64); err == nil {
				cfg.Retrieval.Weights.Recency = f
			}
			if f, err := strconv.ParseFloat(parts[3], 64); err == nil {
				cfg.Retrieval.Weights.SuccessRate = f
			}
		}
	}

	if v := os.Getenv("RB_METRICS_ENABLED"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Metrics.Enabled = b
		}
	}
	if v := os.Getenv("RB_METRICS_ADDRESS"); v != "" {
		cfg.Metrics.Address = v
	}
	if v := os.Getenv("RB_API_ADDRESS"); v != "" {
		cfg.API.Address = v
	}
	if v := os.Getenv("RB_API_KEY"); v != "" {
		cfg.API.APIKey = v
	}
	if v := os.Getenv("RB_GRPC_ENABLED"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.GRPC.Enabled = b
		}
	}
	if v := os.Getenv("RB_GRPC_ADDRESS"); v != "" {
		cfg.GRPC.Address = v
	}
	if v := os.Getenv("RB_LLM_OPENAI_API_KEY"); v != "" {
		cfg.LLM.OpenAI.APIKey = v
	}
	if v := os.Getenv("RB_LLM_OPENAI_BASE_URL"); v != "" {
		cfg.LLM.OpenAI.BaseURL = v
	}
	if v := os.Getenv("RB_LLM_OPENAI_MODEL"); v != "" {
		cfg.LLM.OpenAI.Model = v
	}
	if v := os.Getenv("RB_LLM_OPENAI_MAX_TOKENS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			cfg.LLM.OpenAI.MaxTokens = n
		}
	}
	if v := os.Getenv("RB_MCP_ENABLED"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.MCP.Enabled = b
		}
	}
	if v := os.Getenv("RB_MCP_TRANSPORT"); v != "" {
		cfg.MCP.Transport = v
	}
	if v := os.Getenv("RB_MCP_NAME"); v != "" {
		cfg.MCP.Name = v
	}
	if v := os.Getenv("RB_MCP_VERSION"); v != "" {
		cfg.MCP.Version = v
	}
}
