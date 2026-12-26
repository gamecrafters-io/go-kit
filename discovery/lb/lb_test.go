package lb_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/discovery/lb"
)

func TestRoundRobinAndRandom(t *testing.T) {
	epA := func(_ context.Context, _ struct{}) (string, error) { return "a", nil }
	epB := func(_ context.Context, _ struct{}) (string, error) { return "b", nil }
	epC := func(_ context.Context, _ struct{}) (string, error) { return "c", nil }

	fixed := discovery.FixedEndpointer[struct{}, string]{epA, epB, epC}
	rr := lb.NewRoundRobin[struct{}, string](fixed)

	wantSeq := []string{"a", "b", "c", "a"}
	for i, want := range wantSeq {
		ep, err := rr.Endpoint()
		if err != nil {
			t.Fatalf("RoundRobin.Endpoint() call %d unexpected error: %v", i, err)
		}
		got, err := ep(t.Context(), struct{}{})
		if err != nil || got != want {
			t.Errorf("RoundRobin call %d = (%q, %v), want (%q, nil)", i, got, err, want)
		}
	}

	rnd := lb.NewRandom[struct{}, string](fixed)
	for i := range 10 {
		ep, err := rnd.Endpoint()
		if err != nil {
			t.Fatalf("Random.Endpoint() call %d unexpected error: %v", i, err)
		}
		got, err := ep(t.Context(), struct{}{})
		if err != nil || (got != "a" && got != "b" && got != "c") {
			t.Errorf("Random call %d = (%q, %v), want one of a/b/c", i, got, err)
		}
	}

	empty := discovery.FixedEndpointer[struct{}, string]{}
	if _, err := lb.NewRoundRobin[struct{}, string](empty).Endpoint(); !errors.Is(err, lb.ErrNoEndpoints) {
		t.Errorf("RoundRobin(empty).Endpoint() err = %v, want %v", err, lb.ErrNoEndpoints)
	}
	if _, err := lb.NewRandom[struct{}, string](empty).Endpoint(); !errors.Is(err, lb.ErrNoEndpoints) {
		t.Errorf("Random(empty).Endpoint() err = %v, want %v", err, lb.ErrNoEndpoints)
	}
}
