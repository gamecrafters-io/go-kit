package circuitbreaker_test

import (
	"context"
	"errors"
	"testing"

	"github.com/sony/gobreaker/v2"

	"github.com/gamecrafters-io/go-kit/resilience/circuitbreaker"
)

type bizFailResp struct{ err error }

func (r bizFailResp) Failed() error { return r.err }

func TestGobreakerTripsOnInfraErrorNotDomainFailer(t *testing.T) {
	cb := gobreaker.NewCircuitBreaker[bizFailResp](gobreaker.Settings{
		Name: "payments",
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= 2
		},
	})

	var failInfra bool
	ep := circuitbreaker.NewGobreaker[int, bizFailResp](cb)(
		func(_ context.Context, _ int) (bizFailResp, error) {
			if failInfra {
				return bizFailResp{}, errors.New("connection refused")
			}
			return bizFailResp{err: errors.New("card expired")}, nil
		},
	)

	// Domain Failer responses must not trip the circuit breaker.
	for range 5 {
		resp, err := ep(t.Context(), 1)
		if err != nil || resp.Failed() == nil {
			t.Fatalf("ep(domain fail) = (%+v, %v), want domain Failer with nil transport err", resp, err)
		}
	}

	// Two consecutive infrastructure errors trip the circuit to open state.
	failInfra = true
	_, _ = ep(t.Context(), 1)
	_, _ = ep(t.Context(), 1)

	_, err := ep(t.Context(), 1)
	if !errors.Is(err, gobreaker.ErrOpenState) {
		t.Errorf("ep() when circuit open err = %v, want %v", err, gobreaker.ErrOpenState)
	}
}
