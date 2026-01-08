package scaling

import (
	"context"
	"testing"
)

type stubGenerator struct {
	candidates []Generation
}

func (s stubGenerator) Generate(ctx context.Context, query string, n int) ([]Generation, error) {
	return s.candidates, nil
}

func TestParallelScalerSelectsHighestScore(t *testing.T) {
	gen := stubGenerator{candidates: []Generation{{Response: "a", Score: 0.1}, {Response: "b", Score: 0.9}}}
	scaler := NewParallelScaler(gen, ScoreSelector{})

	best, all, err := scaler.Run(context.Background(), "q", 2)
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("expected 2 candidates")
	}
	if best.Response != "b" {
		t.Fatalf("expected best b, got %s", best.Response)
	}
}
