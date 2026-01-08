package core

import "time"

type OutcomeStatus string

type OutcomeSource string

const (
	OutcomeSuccess OutcomeStatus = "success"
	OutcomeFailure OutcomeStatus = "failure"
	OutcomePartial OutcomeStatus = "partial"
	OutcomeUnknown OutcomeStatus = "unknown"
)

const (
	SourceJudge      OutcomeSource = "judge"
	SourceExecution  OutcomeSource = "execution"
	SourceUser       OutcomeSource = "user"
	SourceValidation OutcomeSource = "validation"
	SourceImplicit   OutcomeSource = "implicit"
)

type FeedbackSignal struct {
	Source    string         `json:"source"`
	Sentiment string         `json:"sentiment"`
	Weight    float64        `json:"weight"`
	Timestamp time.Time      `json:"timestamp"`
	Details   map[string]any `json:"details,omitempty"`
}

type Trajectory struct {
	ID                  string           `json:"id"`
	SessionID           string           `json:"session_id,omitempty"`
	CreatedAt           time.Time        `json:"created_at"`
	Query               string           `json:"query"`
	Context             map[string]any   `json:"context,omitempty"`
	RetrievedPatternIDs []string         `json:"retrieved_patterns,omitempty"`
	Response            string           `json:"response,omitempty"`
	StructuredOutput    map[string]any   `json:"structured_output,omitempty"`
	IntermediateSteps   []map[string]any `json:"intermediate_steps,omitempty"`

	Status        OutcomeStatus `json:"status,omitempty"`
	OutcomeSource OutcomeSource `json:"outcome_source,omitempty"`
	ErrorType     string        `json:"error_type,omitempty"`
	ErrorDetails  string        `json:"error_details,omitempty"`

	Signals []FeedbackSignal `json:"signals,omitempty"`

	DistillationStatus  string   `json:"distillation_status,omitempty"`
	ExtractedPatternIDs []string `json:"extracted_patterns,omitempty"`
	UpdatedPatternIDs   []string `json:"updated_patterns,omitempty"`
}
