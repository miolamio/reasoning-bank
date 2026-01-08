package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"

	"reasoningbank/pkg/adapters/intentparser"
	"reasoningbank/pkg/core"
	"reasoningbank/pkg/learning"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/providers/llm"
	"reasoningbank/pkg/sdk"
	"reasoningbank/pkg/storage"
)

type Server struct {
	service      *sdk.Service
	embedder     embedding.Provider
	llm          llm.Provider
	formatter    *intentparser.PatternFormatter
	trajectories map[string]*core.Trajectory
}

func NewServer(service *sdk.Service, embedder embedding.Provider, provider llm.Provider) *Server {
	return &Server{
		service:      service,
		embedder:     embedder,
		llm:          provider,
		formatter:    intentparser.NewPatternFormatter(),
		trajectories: map[string]*core.Trajectory{},
	}
}

type request struct {
	JSONRPC string         `json:"jsonrpc"`
	ID      any            `json:"id"`
	Method  string         `json:"method"`
	Params  map[string]any `json:"params"`
}

type response struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (s *Server) Serve(ctx context.Context, r io.Reader, w io.Writer) error {
	scanner := bufio.NewScanner(r)
	enc := json.NewEncoder(w)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(bytesTrim(line)) == 0 {
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(response{JSONRPC: "2.0", ID: nil, Error: &rpcError{Code: -32700, Message: "parse_error"}})
			continue
		}
		resp := s.handle(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (s *Server) handle(ctx context.Context, req request) response {
	if req.JSONRPC == "" {
		req.JSONRPC = "2.0"
	}
	switch req.Method {
	case "initialize":
		return ok(req, map[string]any{
			"name":    "reasoning-bank",
			"version": "1.0.0",
			"capabilities": map[string]any{
				"tools":     true,
				"resources": true,
				"prompts":   true,
			},
		})
	case "tools/list":
		return ok(req, s.listTools())
	case "tools/call":
		return s.callTool(ctx, req)
	case "resources/list":
		return ok(req, s.listResources())
	case "resources/read":
		return s.readResource(ctx, req)
	case "prompts/list":
		return ok(req, s.listPrompts())
	case "prompts/get":
		return s.getPrompt(req)
	default:
		return errResp(req, -32601, "method_not_found")
	}
}

func (s *Server) listTools() map[string]any {
	return map[string]any{
		"tools": []map[string]any{
			{"name": "reasoning_bank_retrieve", "description": "Retrieve relevant patterns", "input_schema": map[string]any{"type": "object"}},
			{"name": "reasoning_bank_store", "description": "Store a new pattern", "input_schema": map[string]any{"type": "object"}},
			{"name": "reasoning_bank_feedback", "description": "Record feedback for trajectory", "input_schema": map[string]any{"type": "object"}},
			{"name": "reasoning_bank_judge", "description": "Judge response for query", "input_schema": map[string]any{"type": "object"}},
			{"name": "reasoning_bank_extract", "description": "Extract patterns from trajectory", "input_schema": map[string]any{"type": "object"}},
			{"name": "reasoning_bank_stats", "description": "Get reasoning bank stats", "input_schema": map[string]any{"type": "object"}},
		},
	}
}

func (s *Server) listResources() map[string]any {
	return map[string]any{
		"resources": []map[string]any{
			{"uri": "reasoning_bank://patterns", "description": "List all patterns"},
			{"uri": "reasoning_bank://patterns/{id}", "description": "Get pattern by ID"},
			{"uri": "reasoning_bank://trajectories", "description": "List trajectories"},
			{"uri": "reasoning_bank://stats", "description": "Current stats"},
		},
	}
}

func (s *Server) listPrompts() map[string]any {
	return map[string]any{
		"prompts": []map[string]any{
			{"name": "reasoning_bank_inject", "description": "Prompt section with retrieved patterns"},
			{"name": "reasoning_bank_extraction_prompt", "description": "Prompt for extraction"},
		},
	}
}

func (s *Server) getPrompt(req request) response {
	name, _ := req.Params["name"].(string)
	switch name {
	case "reasoning_bank_inject":
		return ok(req, map[string]any{"prompt": "## LEARNED STRATEGIES\n{{patterns}}"})
	case "reasoning_bank_extraction_prompt":
		return ok(req, map[string]any{"prompt": "Extract patterns from query/response. Return JSON."})
	default:
		return errResp(req, -32602, "unknown_prompt")
	}
}

func (s *Server) callTool(ctx context.Context, req request) response {
	name, _ := req.Params["name"].(string)
	args, _ := req.Params["arguments"].(map[string]any)
	switch name {
	case "reasoning_bank_retrieve":
		return s.toolRetrieve(ctx, req, args)
	case "reasoning_bank_store":
		return s.toolStore(ctx, req, args)
	case "reasoning_bank_feedback":
		return s.toolFeedback(req, args)
	case "reasoning_bank_judge":
		return s.toolJudge(req, args)
	case "reasoning_bank_extract":
		return s.toolExtract(req, args)
	case "reasoning_bank_stats":
		return s.toolStats(ctx, req)
	default:
		return errResp(req, -32602, "unknown_tool")
	}
}

func (s *Server) toolRetrieve(ctx context.Context, req request, args map[string]any) response {
	query, _ := args["query"].(string)
	if strings.TrimSpace(query) == "" {
		return errResp(req, -32602, "query_required")
	}
	domain, _ := args["domain"].(string)
	results, err := s.service.RetrievePatterns(ctx, query, core.PatternFilter{Domain: domain})
	if err != nil {
		return errResp(req, -32000, err.Error())
	}
	formatted := s.formatter.Format(toPatterns(results), intentparser.FormatOptions{Mode: intentparser.FormatFull})
	return ok(req, map[string]any{"results": results, "prompt": formatted})
}

func (s *Server) toolStore(ctx context.Context, req request, args map[string]any) response {
	data, _ := json.Marshal(args)
	var pattern core.Pattern
	if err := json.Unmarshal(data, &pattern); err != nil {
		return errResp(req, -32602, "invalid_pattern")
	}
	if pattern.ID == "" {
		pattern.ID = uuid.NewString()
	}
	if err := s.ensureEmbedding(ctx, &pattern); err != nil {
		return errResp(req, -32602, err.Error())
	}
	if err := s.service.StorePattern(ctx, pattern); err != nil {
		return errResp(req, -32000, err.Error())
	}
	return ok(req, map[string]any{"pattern_id": pattern.ID})
}

func (s *Server) toolFeedback(req request, args map[string]any) response {
	trajID, _ := args["trajectory_id"].(string)
	if trajID == "" {
		return errResp(req, -32602, "trajectory_id_required")
	}
	traj := s.getOrCreateTrajectory(trajID)
	traj.Signals = append(traj.Signals, core.FeedbackSignal{
		Source:    fmt.Sprintf("%v", args["source"]),
		Sentiment: fmt.Sprintf("%v", args["sentiment"]),
		Weight:    1.0,
		Timestamp: time.Now(),
		Details:   map[string]any{"details": args["details"]},
	})
	return ok(req, map[string]any{"success": true})
}

func (s *Server) toolJudge(req request, args map[string]any) response {
	query, _ := args["query"].(string)
	resp, _ := args["response"].(string)
	domainRules, _ := args["domain_rules"].(string)
	if strings.TrimSpace(query) == "" || strings.TrimSpace(resp) == "" {
		return errResp(req, -32602, "query_and_response_required")
	}
	if s.llm == nil {
		return errResp(req, -32000, "llm_not_configured")
	}
	judge := learning.NewLLMJudge(s.llm, func(t core.Trajectory) string {
		return fmt.Sprintf("Evaluate response quality for the query. Return JSON with outcome, confidence, reasoning. Query: %s Response: %s Domain rules: %s", query, resp, domainRules)
	})
	outcome, err := judge.Evaluate(context.Background(), core.Trajectory{})
	if err != nil {
		return errResp(req, -32000, err.Error())
	}
	return ok(req, map[string]any{"outcome": outcome.Status, "confidence": outcome.Confidence, "reasoning": outcome.Reason})
}

func (s *Server) toolExtract(req request, args map[string]any) response {
	query, _ := args["query"].(string)
	resp, _ := args["response"].(string)
	outcome, _ := args["outcome"].(string)
	domain, _ := args["domain"].(string)
	if strings.TrimSpace(query) == "" || strings.TrimSpace(resp) == "" {
		return errResp(req, -32602, "query_and_response_required")
	}
	if s.llm == nil {
		return errResp(req, -32000, "llm_not_configured")
	}
	extractor := learning.NewExtractor(learning.NewLLMExtractor(s.llm), s.embedder)
	parsedOutcome := core.OutcomeSuccess
	if strings.ToLower(outcome) == "failure" {
		parsedOutcome = core.OutcomeFailure
	}
	patterns, err := extractor.Extract(context.Background(), learning.ExtractorInput{
		Trajectory: core.Trajectory{Query: query, Response: resp},
		Outcome:    parsedOutcome,
		Domain:     domain,
	})
	if err != nil {
		return errResp(req, -32000, err.Error())
	}
	return ok(req, map[string]any{"patterns": patterns})
}

func (s *Server) toolStats(ctx context.Context, req request) response {
	patterns, err := s.service.ListPatterns(ctx, 1000, 0)
	if err != nil {
		return errResp(req, -32000, err.Error())
	}
	return ok(req, map[string]any{"pattern_count": len(patterns)})
}

func (s *Server) readResource(ctx context.Context, req request) response {
	uri, _ := req.Params["uri"].(string)
	if uri == "reasoning_bank://patterns" {
		items, err := s.service.ListPatterns(ctx, 1000, 0)
		if err != nil {
			return errResp(req, -32000, err.Error())
		}
		return ok(req, map[string]any{"items": items})
	}
	if strings.HasPrefix(uri, "reasoning_bank://patterns/") {
		id := strings.TrimPrefix(uri, "reasoning_bank://patterns/")
		pattern, err := s.service.GetPattern(ctx, id)
		if err != nil {
			return errResp(req, -32000, err.Error())
		}
		return ok(req, map[string]any{"pattern": pattern})
	}
	if uri == "reasoning_bank://trajectories" {
		items := make([]*core.Trajectory, 0, len(s.trajectories))
		for _, t := range s.trajectories {
			items = append(items, t)
		}
		return ok(req, map[string]any{"items": items})
	}
	if uri == "reasoning_bank://stats" {
		return s.toolStats(ctx, req)
	}
	return errResp(req, -32602, "unknown_resource")
}

func (s *Server) getOrCreateTrajectory(id string) *core.Trajectory {
	if t, ok := s.trajectories[id]; ok {
		return t
	}
	traj := &core.Trajectory{ID: id, CreatedAt: time.Now()}
	s.trajectories[id] = traj
	return traj
}

func (s *Server) ensureEmbedding(ctx context.Context, pattern *core.Pattern) error {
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

func ok(req request, result any) response {
	return response{JSONRPC: "2.0", ID: req.ID, Result: result}
}

func errResp(req request, code int, message string) response {
	return response{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: code, Message: message}}
}

func bytesTrim(b []byte) []byte {
	return []byte(strings.TrimSpace(string(b)))
}

func toPatterns(results []storage.PatternSearchResult) []core.Pattern {
	out := make([]core.Pattern, 0, len(results))
	for _, res := range results {
		out = append(out, res.Pattern)
	}
	return out
}
