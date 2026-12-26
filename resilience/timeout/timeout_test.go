package timeout_test

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gamecrafters-io/go-kit/resilience/timeout"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

func TestTimeoutMiddlewareSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slowEP := func(ctx context.Context, d time.Duration) (string, error) {
			timer := time.NewTimer(d)
			defer timer.Stop()
			select {
			case <-ctx.Done():
				return "", ctx.Err()
			case <-timer.C:
				return "ok", nil
			}
		}

		ep := timeout.Middleware[time.Duration, string](200*time.Millisecond, nil)(slowEP)

		got, err := ep(t.Context(), 100*time.Millisecond)
		if err != nil || got != "ok" {
			t.Errorf("ep(100ms) = (%q, %v), want (\"ok\", nil)", got, err)
		}

		_, err = ep(t.Context(), 250*time.Millisecond)
		if !errors.Is(err, timeout.ErrTimedOut) {
			t.Fatalf("ep(250ms) err = %v, want %v", err, timeout.ErrTimedOut)
		}
		if se, ok := errors.AsType[kithttp.StatusError](err); !ok || se.StatusCode() != http.StatusGatewayTimeout {
			t.Errorf("ErrTimedOut status = (%v, %v), want 504", se, ok)
		}
	})
}
