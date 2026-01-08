package scaling

import (
	"context"
	"testing"
)

type stubCritic struct{}

type stubRefiner struct {
	refined string
}

func (s stubCritic) Critique(ctx context.Context, query string, response string) (Critique, error) {
	if response == "ok" {
		return Critique{Notes: "done", ShouldStop: true}, nil
	}
	return Critique{Notes: "improve", ShouldStop: false}, nil
}

func (s stubRefiner) Refine(ctx context.Context, query string, response string, critique Critique) (string, error) {
	return s.refined, nil
}

func TestSequentialStopsOnCritic(t *testing.T) {
	critic := stubCritic{}
	refiner := stubRefiner{refined: "ok"}
	scaler := NewSequentialScaler(critic, refiner, 3)

	final, critiques, err := scaler.Run(context.Background(), "q", "start")
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if final != "ok" {
		t.Fatalf("expected ok, got %s", final)
	}
	if len(critiques) == 0 {
		t.Fatalf("expected critiques")
	}
}
