package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"reasoningbank/internal/config"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/retriever"
	"reasoningbank/pkg/sdk"
	"reasoningbank/pkg/storage/qdrant"
	"reasoningbank/pkg/transport/grpcapi"
	"reasoningbank/pkg/transport/httpapi"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"
	pb "reasoningbank/pkg/transport/grpcapi/pb/proto/reasoningbank/v1"
)

func main() {
	configPath := flag.String("config", "config/config.yaml", "path to config yaml")
	flag.Parse()

	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	if err := waitForQdrant(context.Background(), cfg.Storage.QdrantURL, 30*time.Second); err != nil {
		log.Fatalf("qdrant not ready: %v", err)
	}

	store, linkStore, embedder, err := buildDependencies(cfg)
	if err != nil {
		log.Fatalf("init dependencies: %v", err)
	}
	retr := retriever.NewWithLinks(store, linkStore, embedder, retriever.Config{
		TopK:        cfg.Retrieval.TopK,
		RecencyDays: cfg.Retrieval.RecencyDays,
		Weights: retriever.Weights{
			Similarity:  cfg.Retrieval.Weights.Similarity,
			Confidence:  cfg.Retrieval.Weights.Confidence,
			Recency:     cfg.Retrieval.Weights.Recency,
			SuccessRate: cfg.Retrieval.Weights.SuccessRate,
		},
	})
	service := sdk.New(store, retr)
	apiServer := httpapi.New(service, embedder, httpapi.Config{APIKey: cfg.API.APIKey})
	startGRPC(service, embedder, cfg)

	apiMux := http.NewServeMux()
	apiMux.Handle("/", apiServer.Handler())
	apiMux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	if cfg.Metrics.Enabled && cfg.Metrics.Address == "" {
		apiMux.Handle("/metrics", promhttp.Handler())
	}

	apiAddr := cfg.API.Address
	if apiAddr == "" {
		apiAddr = ":8080"
	}
	apiSrv := &http.Server{
		Addr:              apiAddr,
		Handler:           apiMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	metricsAddr := cfg.Metrics.Address
	if metricsAddr == "" || metricsAddr == apiAddr {
		log.Printf("api server listening on %s", apiSrv.Addr)
		if err := apiSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("api server error: %v", err)
		}
		return
	}

	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	metricsSrv := &http.Server{
		Addr:              metricsAddr,
		Handler:           metricsMux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("metrics server listening on %s", metricsSrv.Addr)
		if err := metricsSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("metrics server error: %v", err)
		}
	}()

	log.Printf("api server listening on %s", apiSrv.Addr)
	if err := apiSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("api server error: %v", err)
	}
}

func buildDependencies(cfg config.Config) (*qdrant.Store, *qdrant.LinkStore, embedding.Provider, error) {
	client, err := qdrant.NewClient(cfg.Storage.QdrantURL)
	if err != nil {
		return nil, nil, nil, err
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
			return nil, nil, nil, err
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
			return nil, nil, nil, err
		}
		embedder = provider
	}

	if embedder == nil {
		dim := cfg.Embedding.OpenAI.Dimensions
		if dim == 0 {
			dim = 1536
		}
		log.Printf("embedding provider not configured, using noop provider with dimensions=%d", dim)
		embedder = embedding.NewNoopProvider(dim)
	}

	vectorSize := embedder.Dimensions()
	store, err := qdrant.NewStore(client, cfg.Storage.CollectionName, vectorSize)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := store.EnsureCollection(context.Background()); err != nil {
		return nil, nil, nil, err
	}
	linkStore, err := qdrant.NewLinkStore(client, cfg.Storage.LinkCollectionName)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := linkStore.EnsureCollection(context.Background()); err != nil {
		return nil, nil, nil, err
	}
	return store, linkStore, embedder, nil
}

func startGRPC(service *sdk.Service, embedder embedding.Provider, cfg config.Config) {
	if !cfg.GRPC.Enabled {
		return
	}
	addr := cfg.GRPC.Address
	if addr == "" {
		addr = ":50051"
	}
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("grpc listen: %v", err)
	}

	server := grpc.NewServer(grpc.UnaryInterceptor(grpcapi.UnaryAPIKeyInterceptor(cfg.API.APIKey)))
	pb.RegisterReasoningBankServer(server, grpcapi.NewServer(service, embedder, cfg.API.APIKey))

	go func() {
		log.Printf("grpc server listening on %s", addr)
		if err := server.Serve(listener); err != nil {
			log.Fatalf("grpc server error: %v", err)
		}
	}()
}

func waitForQdrant(ctx context.Context, baseURL string, timeout time.Duration) error {
	if strings.TrimSpace(baseURL) == "" {
		return fmt.Errorf("qdrant base url is required")
	}
	baseURL = strings.TrimRight(baseURL, "/")
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	var lastErr error

	for attempt := 1; time.Now().Before(deadline); attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/healthz", nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode/100 == 2 {
				return nil
			}
			lastErr = fmt.Errorf("unexpected status %d", resp.StatusCode)
		} else {
			lastErr = err
		}
		time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
	}
	return fmt.Errorf("timeout after %s: %w", timeout, lastErr)
}
