package scaling

import (
	"context"
	"errors"
	"time"
)

type SCECContainer struct {
	ID          string
	Query       string
	Context     map[string]any
	Expected    string
	CachedCalls map[string]any
	RandomSeed  int64
	ConfigHash  string
	CreatedAt   time.Time
}

type ABResult struct {
	ControlScore   float64
	CandidateScore float64
	Winner         string
}

type ABVerifier interface {
	Verify(ctx context.Context, container SCECContainer) (ABResult, error)
}

type SCECVerifier struct {
	verifier  ABVerifier
	threshold float64
}

func NewSCECVerifier(verifier ABVerifier, threshold float64) *SCECVerifier {
	if threshold == 0 {
		threshold = 0.05
	}
	return &SCECVerifier{verifier: verifier, threshold: threshold}
}

func (s *SCECVerifier) Admit(ctx context.Context, container SCECContainer) (bool, ABResult, error) {
	if s.verifier == nil {
		return false, ABResult{}, errors.New("verifier_required")
	}
	result, err := s.verifier.Verify(ctx, container)
	if err != nil {
		return false, result, err
	}
	improvement := result.CandidateScore - result.ControlScore
	return improvement >= s.threshold, result, nil
}
