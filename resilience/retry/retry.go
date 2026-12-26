// Package retry implements single-endpoint retries and load-balanced failover.
package retry

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gamecrafters-io/go-kit/discovery/lb"
	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/resilience/backoff"
)

// RetryError aggregates all errors encountered across failed retry attempts.
type RetryError struct {
	Errors []error
	Final  error
}

// Error formats the final failure alongside any prior attempt errors.
func (e RetryError) Error() string {
	if len(e.Errors) <= 1 {
		if e.Final != nil {
			return e.Final.Error()
		}
		return "retry failed"
	}
	var b strings.Builder
	b.WriteString(e.Final.Error())
	b.WriteString(" (previously: ")
	for i := 0; i < len(e.Errors)-1; i++ {
		if i > 0 {
			b.WriteString("; ")
		}
		b.WriteString(e.Errors[i].Error())
	}
	b.WriteByte(')')
	return b.String()
}

// Unwrap returns all collected attempt errors for errors.Is and errors.AsType.
func (e RetryError) Unwrap() []error {
	return e.Errors
}

// ShouldRetryFunc reports whether another attempt should run after attempt (1-based)
// failed with err.
type ShouldRetryFunc func(attempt int, err error) bool

// Policy configures retry bounds, overall timeout, backoff delay, and error filtering.
type Policy struct {
	MaxAttempts int
	Timeout     time.Duration
	Backoff     backoff.Strategy
	ShouldRetry ShouldRetryFunc
}

// Middleware wraps a single Endpoint with retry logic governed by policy.
func Middleware[Req, Resp any](policy Policy) endpoint.Middleware[Req, Resp] {
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return execute(policy, func() (endpoint.Endpoint[Req, Resp], error) {
			return next, nil
		})
	}
}

// Balance wraps a load balancer and returns a typed Endpoint that retries failed
// calls across freshly selected endpoints according to policy.
func Balance[Req, Resp any](b lb.Balancer[Req, Resp], policy Policy) endpoint.Endpoint[Req, Resp] {
	if b == nil {
		panic("retry: nil lb.Balancer")
	}
	return execute(policy, b.Endpoint)
}

func execute[Req, Resp any](policy Policy, pick func() (endpoint.Endpoint[Req, Resp], error)) endpoint.Endpoint[Req, Resp] {
	maxAttempts := max(policy.MaxAttempts, 1)
	return func(ctx context.Context, req Req) (Resp, error) {
		var zero Resp
		callCtx := ctx
		var cancel context.CancelFunc
		if policy.Timeout > 0 {
			callCtx, cancel = context.WithTimeout(ctx, policy.Timeout)
			defer cancel()
		}

		var collected []error
		for attempt := 1; attempt <= maxAttempts; attempt++ {
			if err := callCtx.Err(); err != nil {
				collected = append(collected, err)
				return zero, RetryError{Errors: collected, Final: err}
			}

			ep, err := pick()
			if err == nil {
				var resp Resp
				resp, err = ep(callCtx, req)
				if err == nil {
					return resp, nil
				}
			}

			wrapped := fmt.Errorf("attempt %d: %w", attempt, err)
			collected = append(collected, wrapped)

			if attempt == maxAttempts {
				return zero, RetryError{Errors: collected, Final: err}
			}
			if policy.ShouldRetry != nil && !policy.ShouldRetry(attempt, err) {
				return zero, RetryError{Errors: collected, Final: err}
			}

			if policy.Backoff != nil {
				if waitDur := policy.Backoff.Duration(attempt); waitDur > 0 {
					if sleepErr := sleepContext(callCtx, waitDur); sleepErr != nil {
						collected = append(collected, sleepErr)
						return zero, RetryError{Errors: collected, Final: sleepErr}
					}
				}
			}
		}
		return zero, RetryError{}
	}
}

func sleepContext(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
