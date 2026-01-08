package main

import (
	"context"
	"flag"
	"log"
	"os"

	"reasoningbank/internal/config"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/providers/llm"
	"reasoningbank/pkg/retriever"
	"reasoningbank/pkg/sdk"
	"reasoningbank/pkg/storage/qdrant"
	"reasoningbank/pkg/transport/mcp"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "path to config yaml")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	client, err := qdrant.NewClient(cfg.Storage.QdrantURL)
	if err != nil {
		log.Fatalf("qdrant: %v", err)
	}

	var embedder embedding.Provider
	if cfg.Embedding.AllLAM.BaseURL != "" {
		provider, err := embedding.NewAllLAMProvider(embedding.OpenAICompatibleConfig{
			APIKey:     cfg.Embedding.AllLAM.APIKey,
			BaseURL:    cfg.Embedding.AllLAM.BaseURL,
			Model:      cfg.Embedding.AllLAM.Model,
			Dimensions: cfg.Embedding.AllLAM.Dimensions,
		})
		if err != nil {
			log.Fatalf("alllam embedder: %v", err)
		}
		embedder = provider
	} else if cfg.Embedding.OpenAI.APIKey != "" {
		provider, err := embedding.NewOpenAIProvider(embedding.OpenAIConfig{
			APIKey:     cfg.Embedding.OpenAI.APIKey,
			BaseURL:    cfg.Embedding.OpenAI.BaseURL,
			Model:      cfg.Embedding.OpenAI.Model,
			Dimensions: cfg.Embedding.OpenAI.Dimensions,
		})
		if err != nil {
			log.Fatalf("openai embedder: %v", err)
		}
		embedder = provider
	} else {
		embedder = embedding.NewNoopProvider(1536)
	}

	store, err := qdrant.NewStore(client, cfg.Storage.CollectionName, embedder.Dimensions())
	if err != nil {
		log.Fatalf("store: %v", err)
	}
	if err := store.EnsureCollection(context.Background()); err != nil {
		log.Fatalf("ensure collection: %v", err)
	}

	retr := retriever.New(store, embedder, retriever.Config{TopK: cfg.Retrieval.TopK})
	service := sdk.New(store, retr)

	var llmProvider llm.Provider
	if cfg.LLM.OpenAI.APIKey != "" {
		provider, err := llm.NewOpenAIProvider(llm.OpenAIConfig{
			APIKey:    cfg.LLM.OpenAI.APIKey,
			BaseURL:   cfg.LLM.OpenAI.BaseURL,
			Model:     cfg.LLM.OpenAI.Model,
			MaxTokens: cfg.LLM.OpenAI.MaxTokens,
		})
		if err != nil {
			log.Fatalf("openai llm: %v", err)
		}
		llmProvider = provider
	}

	server := mcp.NewServer(service, embedder, llmProvider)
	if err := server.Serve(context.Background(), os.Stdin, os.Stdout); err != nil {
		log.Fatalf("mcp server error: %v", err)
	}
}
