package scaling

import (
	"context"
	"testing"
	"time"
)

type stubVerifier struct {
	result ABResult
}

func (s stubVerifier) Verify(ctx context.Context, container SCECContainer) (ABResult, error) {
	return s.result, nil
}

func TestSCECAdmission(t *testing.T) {
	verifier := stubVerifier{result: ABResult{ControlScore: 0.4, CandidateScore: 0.5, Winner: "candidate"}}
	scec := NewSCECVerifier(verifier, 0.05)

	admit, result, err := scec.Admit(context.Background(), SCECContainer{ID: "c1", Query: "q", CreatedAt: time.Now()})
	if err != nil {
		t.Fatalf("admit: %v", err)
	}
	if !admit {
		t.Fatalf("expected admit, got reject")
	}
	if result.Winner != "candidate" {
		t.Fatalf("expected candidate winner")
	}
}
