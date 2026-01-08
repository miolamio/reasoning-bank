package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/sdk"
)

type Config struct {
	APIKey string
}

type Server struct {
	service  *sdk.Service
	embedder embedding.Provider
	cfg      Config
}

func New(service *sdk.Service, embedder embedding.Provider, cfg Config) *Server {
	return &Server{service: service, embedder: embedder, cfg: cfg}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/patterns", s.handlePatterns)
	mux.HandleFunc("/v1/patterns/", s.handlePatternByID)
	mux.HandleFunc("/v1/retrieve", s.handleRetrieve)
	mux.HandleFunc("/v1/feedback", s.handleFeedback)
	return s.withAuth(mux)
}

func (s *Server) withAuth(next http.Handler) http.Handler {
	if s.cfg.APIKey == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != s.cfg.APIKey {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handlePatterns(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var pattern core.Pattern
		if err := json.NewDecoder(r.Body).Decode(&pattern); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
			return
		}
		if err := s.ensurePatternEmbedding(r.Context(), &pattern); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}
		if pattern.ID == "" {
			pattern.ID = uuid.NewString()
		}
		if err := s.service.StorePattern(r.Context(), pattern); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusCreated, pattern)
	case http.MethodGet:
		limit := parseInt(r.URL.Query().Get("limit"), 50)
		offset := parseInt(r.URL.Query().Get("offset"), 0)
		items, err := s.service.ListPatterns(r.Context(), limit, offset)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, items)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}

func (s *Server) handlePatternByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/patterns/")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing_id"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		pattern, err := s.service.GetPattern(r.Context(), id)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, http.StatusOK, pattern)
	case http.MethodDelete:
		if err := s.service.DeletePattern(r.Context(), id); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
	}
}

func (s *Server) handleRetrieve(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var req struct {
		Query           string             `json:"query"`
		Domain          string             `json:"domain,omitempty"`
		Tags            []string           `json:"tags,omitempty"`
		PatternTypes    []core.PatternType `json:"pattern_types,omitempty"`
		IncludeNegative bool               `json:"include_negative,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if strings.TrimSpace(req.Query) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing_query"})
		return
	}

	filter := core.PatternFilter{
		Domain:          req.Domain,
		Tags:            req.Tags,
		PatternTypes:    req.PatternTypes,
		IncludeNegative: req.IncludeNegative,
	}

	results, err := s.service.RetrievePatterns(r.Context(), req.Query, filter)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, results)
}

func (s *Server) handleFeedback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method_not_allowed"})
		return
	}
	var req struct {
		PatternID string             `json:"pattern_id"`
		Outcome   core.OutcomeStatus `json:"outcome"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_json"})
		return
	}
	if strings.TrimSpace(req.PatternID) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing_pattern_id"})
		return
	}
	if req.Outcome == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing_outcome"})
		return
	}
	updated, err := s.service.RecordOutcome(r.Context(), req.PatternID, req.Outcome)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) ensurePatternEmbedding(ctx context.Context, pattern *core.Pattern) error {
	if pattern == nil {
		return errors.New("pattern_required")
	}
	if len(pattern.Vector.Embedding) > 0 {
		return nil
	}
	if s.embedder == nil {
		return errors.New("embedding_missing")
	}
	text := strings.TrimSpace(pattern.Title + " " + pattern.Description + " " + pattern.Reasoning)
	if text == "" {
		return errors.New("embedding_text_missing")
	}
	vec, err := s.embedder.Embed(ctx, text)
	if err != nil {
		return err
	}
	pattern.Vector.Embedding = vec
	pattern.Vector.EmbeddingModel = s.embedder.ModelName()
	return nil
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	v, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return v
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func WriteTimeoutServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}
}
