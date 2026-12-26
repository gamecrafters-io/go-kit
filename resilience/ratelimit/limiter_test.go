package ratelimit_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gamecrafters-io/go-kit/resilience/ratelimit"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

func TestErroringAndDelayingTokenBucketSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		bucket := ratelimit.NewTokenBucket(10, 2) // 1 token per 100ms, burst 2
		echo := func(_ context.Context, v int) (int, error) { return v, nil }

		rejectEP := ratelimit.NewErroring[int, int](bucket)(echo)
		if _, err := rejectEP(t.Context(), 1); err != nil {
			t.Fatalf("rejectEP(1) unexpected error: %v", err)
		}
		if _, err := rejectEP(t.Context(), 2); err != nil {
			t.Fatalf("rejectEP(2) unexpected error: %v", err)
		}
		_, err := rejectEP(t.Context(), 3)
		if !errors.Is(err, ratelimit.ErrLimited) {
			t.Fatalf("rejectEP(3) err = %v, want %v", err, ratelimit.ErrLimited)
		}
		if se, ok := errors.AsType[kithttp.StatusError](err); !ok || se.StatusCode() != http.StatusTooManyRequests {
			t.Errorf("ErrLimited status = (%v, %v), want 429", se, ok)
		}

		delayEP := ratelimit.NewDelaying[int, int](bucket)(echo)
		start := time.Now()
		if _, err := delayEP(t.Context(), 4); err != nil {
			t.Fatalf("delayEP(4) unexpected error: %v", err)
		}
		if elapsed := time.Since(start); elapsed != 100*time.Millisecond {
			t.Errorf("delayEP(4) elapsed = %v, want 100ms", elapsed)
		}

		// Cancel context while waiting for the next token.
		cancelCtx, cancel := context.WithTimeout(t.Context(), 40*time.Millisecond)
		defer cancel()
		if _, err := delayEP(cancelCtx, 5); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("delayEP(short deadline) err = %v, want %v", err, context.DeadlineExceeded)
		}
	})
}
