package grpcapi

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"reasoningbank/pkg/core"
	"reasoningbank/pkg/providers/embedding"
	"reasoningbank/pkg/sdk"
	pb "reasoningbank/pkg/transport/grpcapi/pb/proto/reasoningbank/v1"
)

type Server struct {
	pb.UnimplementedReasoningBankServer
	service  *sdk.Service
	embedder embedding.Provider
	apiKey   string
}

func NewServer(service *sdk.Service, embedder embedding.Provider, apiKey string) *Server {
	return &Server{service: service, embedder: embedder, apiKey: apiKey}
}

func UnaryAPIKeyInterceptor(apiKey string) grpc.UnaryServerInterceptor {
	if apiKey == "" {
		return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
			return handler(ctx, req)
		}
	}
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			return nil, status.Error(codes.Unauthenticated, "missing metadata")
		}
		keys := md.Get("x-api-key")
		if len(keys) == 0 || keys[0] != apiKey {
			return nil, status.Error(codes.Unauthenticated, "unauthorized")
		}
		return handler(ctx, req)
	}
}

func (s *Server) StorePattern(ctx context.Context, req *pb.StorePatternRequest) (*pb.PatternResponse, error) {
	if req == nil || req.Pattern == nil {
		return nil, status.Error(codes.InvalidArgument, "pattern_required")
	}
	pattern := toCorePattern(req.Pattern)
	if pattern.ID == "" {
		pattern.ID = uuid.NewString()
	}
	if err := s.ensureEmbedding(ctx, &pattern); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err := s.service.StorePattern(ctx, pattern); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.PatternResponse{Pattern: toProtoPattern(pattern)}, nil
}

func (s *Server) GetPattern(ctx context.Context, req *pb.GetPatternRequest) (*pb.PatternResponse, error) {
	if req == nil || req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id_required")
	}
	pattern, err := s.service.GetPattern(ctx, req.Id)
	if err != nil {
		return nil, status.Error(codes.NotFound, err.Error())
	}
	return &pb.PatternResponse{Pattern: toProtoPattern(pattern)}, nil
}

func (s *Server) DeletePattern(ctx context.Context, req *pb.DeletePatternRequest) (*pb.DeletePatternResponse, error) {
	if req == nil || req.Id == "" {
		return nil, status.Error(codes.InvalidArgument, "id_required")
	}
	if err := s.service.DeletePattern(ctx, req.Id); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &pb.DeletePatternResponse{Success: true}, nil
}

func (s *Server) ListPatterns(ctx context.Context, req *pb.ListPatternsRequest) (*pb.ListPatternsResponse, error) {
	limit := int(req.GetLimit())
	offset := int(req.GetOffset())
	items, err := s.service.ListPatterns(ctx, limit, offset)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]*pb.Pattern, 0, len(items))
	for _, item := range items {
		out = append(out, toProtoPattern(item))
	}
	return &pb.ListPatternsResponse{Patterns: out}, nil
}

func (s *Server) RetrievePatterns(ctx context.Context, req *pb.RetrievePatternsRequest) (*pb.RetrievePatternsResponse, error) {
	if req == nil || strings.TrimSpace(req.Query) == "" {
		return nil, status.Error(codes.InvalidArgument, "query_required")
	}
	filter := core.PatternFilter{
		Domain:          req.Domain,
		Tags:            req.Tags,
		PatternTypes:    toCorePatternTypes(req.PatternTypes),
		IncludeNegative: req.IncludeNegative,
	}
	results, err := s.service.RetrievePatterns(ctx, req.Query, filter)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]*pb.PatternWithScore, 0, len(results))
	for _, res := range results {
		out = append(out, &pb.PatternWithScore{Pattern: toProtoPattern(res.Pattern), Score: res.Score})
	}
	return &pb.RetrievePatternsResponse{Results: out}, nil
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

func toProtoPattern(pattern core.Pattern) *pb.Pattern {
	return &pb.Pattern{
		Id:          pattern.ID,
		Version:     int32(pattern.Version),
		CreatedAt:   timestamppb.New(pattern.CreatedAt),
		UpdatedAt:   timestamppb.New(pattern.UpdatedAt),
		PatternType: toProtoPatternType(pattern.PatternType),
		Domain:      pattern.Domain,
		Tags:        pattern.Tags,
		Title:       pattern.Title,
		Description: pattern.Description,
		Reasoning:   pattern.Reasoning,
		Content:     pattern.Content,
		Examples:    toProtoExamples(pattern.Examples),
		Trigger:     toProtoTrigger(pattern.Trigger),
		Metrics:     toProtoMetrics(pattern.Metrics),
		Vector:      toProtoVector(pattern.Vector),
		Source:      toProtoSource(pattern.Source),
	}
}

func toCorePattern(pattern *pb.Pattern) core.Pattern {
	if pattern == nil {
		return core.Pattern{}
	}
	return core.Pattern{
		ID:          pattern.Id,
		Version:     int(pattern.Version),
		CreatedAt:   toTime(pattern.CreatedAt),
		UpdatedAt:   toTime(pattern.UpdatedAt),
		PatternType: toCorePatternType(pattern.PatternType),
		Domain:      pattern.Domain,
		Tags:        pattern.Tags,
		Title:       pattern.Title,
		Description: pattern.Description,
		Reasoning:   pattern.Reasoning,
		Content:     pattern.Content,
		Examples:    toCoreExamples(pattern.Examples),
		Trigger:     toCoreTrigger(pattern.Trigger),
		Metrics:     toCoreMetrics(pattern.Metrics),
		Vector:      toCoreVector(pattern.Vector),
		Source:      toCoreSource(pattern.Source),
	}
}

func toProtoPatternType(t core.PatternType) pb.PatternType {
	switch t {
	case core.PatternPositive:
		return pb.PatternType_PATTERN_TYPE_POSITIVE
	case core.PatternNegative:
		return pb.PatternType_PATTERN_TYPE_NEGATIVE
	case core.PatternDefault:
		return pb.PatternType_PATTERN_TYPE_DEFAULT
	default:
		return pb.PatternType_PATTERN_TYPE_UNSPECIFIED
	}
}

func toCorePatternType(t pb.PatternType) core.PatternType {
	switch t {
	case pb.PatternType_PATTERN_TYPE_POSITIVE:
		return core.PatternPositive
	case pb.PatternType_PATTERN_TYPE_NEGATIVE:
		return core.PatternNegative
	case pb.PatternType_PATTERN_TYPE_DEFAULT:
		return core.PatternDefault
	default:
		return core.PatternDefault
	}
}

func toCorePatternTypes(values []pb.PatternType) []core.PatternType {
	out := make([]core.PatternType, 0, len(values))
	for _, v := range values {
		out = append(out, toCorePatternType(v))
	}
	return out
}

func toProtoExamples(examples []core.Example) []*pb.Example {
	out := make([]*pb.Example, 0, len(examples))
	for _, ex := range examples {
		correct, _ := structpb.NewStruct(ex.CorrectOutput)
		meta, _ := structpb.NewStruct(ex.AdditionalMeta)
		out = append(out, &pb.Example{
			Input:          ex.Input,
			CorrectOutput:  correct,
			Explanation:    ex.Explanation,
			AdditionalMeta: meta,
		})
	}
	return out
}

func toCoreExamples(examples []*pb.Example) []core.Example {
	out := make([]core.Example, 0, len(examples))
	for _, ex := range examples {
		out = append(out, core.Example{
			Input:          ex.Input,
			CorrectOutput:  ex.CorrectOutput.AsMap(),
			Explanation:    ex.Explanation,
			AdditionalMeta: ex.AdditionalMeta.AsMap(),
		})
	}
	return out
}

func toProtoTrigger(trigger core.Trigger) *pb.Trigger {
	conditions, _ := structpb.NewStruct(trigger.Conditions)
	return &pb.Trigger{Keywords: trigger.Keywords, ContextHints: trigger.ContextHints, Conditions: conditions}
}

func toCoreTrigger(trigger *pb.Trigger) core.Trigger {
	if trigger == nil {
		return core.Trigger{}
	}
	var conditions map[string]any
	if trigger.Conditions != nil {
		conditions = trigger.Conditions.AsMap()
	}
	return core.Trigger{Keywords: trigger.Keywords, ContextHints: trigger.ContextHints, Conditions: conditions}
}

func toProtoMetrics(metrics core.Metrics) *pb.Metrics {
	return &pb.Metrics{
		Confidence:   metrics.Confidence,
		SuccessCount: int32(metrics.SuccessCount),
		FailureCount: int32(metrics.FailureCount),
		LastUsedAt:   timestamppb.New(metrics.LastUsedAt),
		UsageCount:   int32(metrics.UsageCount),
	}
}

func toCoreMetrics(metrics *pb.Metrics) core.Metrics {
	if metrics == nil {
		return core.Metrics{}
	}
	return core.Metrics{
		Confidence:   metrics.Confidence,
		SuccessCount: int(metrics.SuccessCount),
		FailureCount: int(metrics.FailureCount),
		LastUsedAt:   toTime(metrics.LastUsedAt),
		UsageCount:   int(metrics.UsageCount),
	}
}

func toProtoVector(vector core.Vector) *pb.Vector {
	return &pb.Vector{Embedding: vector.Embedding, EmbeddingModel: vector.EmbeddingModel}
}

func toCoreVector(vector *pb.Vector) core.Vector {
	if vector == nil {
		return core.Vector{}
	}
	return core.Vector{Embedding: vector.Embedding, EmbeddingModel: vector.EmbeddingModel}
}

func toProtoSource(source core.Source) *pb.Source {
	return &pb.Source{
		SourceType:         toProtoSourceType(source.SourceType),
		SourceTrajectoryId: source.SourceTrajectoryID,
		ParentIds:          source.ParentIDs,
	}
}

func toCoreSource(source *pb.Source) core.Source {
	if source == nil {
		return core.Source{}
	}
	return core.Source{
		SourceType:         toCoreSourceType(source.SourceType),
		SourceTrajectoryID: source.SourceTrajectoryId,
		ParentIDs:          source.ParentIds,
	}
}

func toProtoSourceType(source core.PatternSource) pb.PatternSource {
	switch source {
	case core.SourceSeed:
		return pb.PatternSource_PATTERN_SOURCE_SEED
	case core.SourceLearned:
		return pb.PatternSource_PATTERN_SOURCE_LEARNED
	case core.SourceManual:
		return pb.PatternSource_PATTERN_SOURCE_MANUAL
	case core.SourceMerged:
		return pb.PatternSource_PATTERN_SOURCE_MERGED
	default:
		return pb.PatternSource_PATTERN_SOURCE_UNSPECIFIED
	}
}

func toCoreSourceType(source pb.PatternSource) core.PatternSource {
	switch source {
	case pb.PatternSource_PATTERN_SOURCE_SEED:
		return core.SourceSeed
	case pb.PatternSource_PATTERN_SOURCE_LEARNED:
		return core.SourceLearned
	case pb.PatternSource_PATTERN_SOURCE_MANUAL:
		return core.SourceManual
	case pb.PatternSource_PATTERN_SOURCE_MERGED:
		return core.SourceMerged
	default:
		return core.SourceManual
	}
}

func toTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}
