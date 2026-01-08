package core

import "time"

type PatternType string

type PatternSource string

type LinkType string

const (
	PatternPositive PatternType = "positive"
	PatternNegative PatternType = "negative"
	PatternDefault  PatternType = "default"
)

const (
	SourceSeed    PatternSource = "seed"
	SourceLearned PatternSource = "learned"
	SourceManual  PatternSource = "manual"
	SourceMerged  PatternSource = "merged"
)

const (
	LinkCauses      LinkType = "causes"
	LinkRequires    LinkType = "requires"
	LinkConflicts   LinkType = "conflicts"
	LinkEnhances    LinkType = "enhances"
	LinkAlternative LinkType = "alternative"
	LinkSupersedes  LinkType = "supersedes"
)

type Example struct {
	Input          string         `json:"input"`
	CorrectOutput  map[string]any `json:"correct_output,omitempty"`
	Explanation    string         `json:"explanation,omitempty"`
	AdditionalMeta map[string]any `json:"additional_meta,omitempty"`
}

type Trigger struct {
	Keywords     []string       `json:"keywords,omitempty"`
	ContextHints []string       `json:"context_hints,omitempty"`
	Conditions   map[string]any `json:"conditions,omitempty"`
}

type Metrics struct {
	Confidence   float64   `json:"confidence,omitempty"`
	SuccessCount int       `json:"success_count,omitempty"`
	FailureCount int       `json:"failure_count,omitempty"`
	LastUsedAt   time.Time `json:"last_used_at,omitempty"`
	UsageCount   int       `json:"usage_count,omitempty"`
}

type Vector struct {
	Embedding      []float32 `json:"embedding,omitempty"`
	EmbeddingModel string    `json:"embedding_model,omitempty"`
}

type Source struct {
	SourceType         PatternSource `json:"source_type,omitempty"`
	SourceTrajectoryID string        `json:"source_trajectory_id,omitempty"`
	ParentIDs          []string      `json:"parent_ids,omitempty"`
}

type Pattern struct {
	ID          string      `json:"id"`
	Version     int         `json:"version"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
	PatternType PatternType `json:"pattern_type"`
	Domain      string      `json:"domain"`
	Tags        []string    `json:"tags,omitempty"`

	Title       string    `json:"title"`
	Description string    `json:"description"`
	Reasoning   string    `json:"reasoning"`
	Content     string    `json:"content"`
	Examples    []Example `json:"examples,omitempty"`

	Trigger Trigger `json:"trigger,omitempty"`
	Metrics Metrics `json:"metrics,omitempty"`
	Vector  Vector  `json:"vector,omitempty"`
	Source  Source  `json:"source,omitempty"`
}

type PatternLink struct {
	ID              string         `json:"id"`
	SourcePatternID string         `json:"source_pattern_id"`
	TargetPatternID string         `json:"target_pattern_id"`
	LinkType        LinkType       `json:"link_type"`
	Strength        float64        `json:"strength"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}
