package retry_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/discovery/lb"
	"github.com/gamecrafters-io/go-kit/resilience/backoff"
	"github.com/gamecrafters-io/go-kit/resilience/retry"
)

func TestBalanceFailoverAndUnwrapSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		errNode1 := errors.New("node-1 down")
		errNode2 := errors.New("node-2 overloaded")

		pool := discovery.FixedEndpointer[string, string]{
			func(_ context.Context, _ string) (string, error) { return "", errNode1 },
			func(_ context.Context, _ string) (string, error) { return "", errNode2 },
			func(_ context.Context, req string) (string, error) { return "node-3:" + req, nil },
		}
		balancer := lb.NewRoundRobin[string, string](pool)

		ep := retry.Balance(balancer, retry.Policy{
			MaxAttempts: 3,
			Timeout:     time.Second,
			Backoff:     backoff.NewConstant(50 * time.Millisecond),
		})

		start := time.Now()
		got, err := ep(t.Context(), "work")
		if err != nil {
			t.Fatalf("Balance() unexpected error: %v", err)
		}
		if got != "node-3:work" {
			t.Errorf("Balance() = %q, want %q", got, "node-3:work")
		}
		if elapsed := time.Since(start); elapsed != 100*time.Millisecond {
			t.Errorf("Balance() elapsed = %v, want 100ms (2 backoffs)", elapsed)
		}

		// Exhaust attempts across 2 failing calls and verify errors.Is unwraps all attempts.
		failEP := retry.Balance(lb.NewRoundRobin[string, string](pool[:2]), retry.Policy{
			MaxAttempts: 2,
			Backoff:     backoff.NewConstant(10 * time.Millisecond),
		})
		_, failErr := failEP(t.Context(), "work")
		if !errors.Is(failErr, errNode1) || !errors.Is(failErr, errNode2) {
			t.Errorf("RetryError Unwrap failed: err = %v, want both errNode1 and errNode2", failErr)
		}
	})
}
