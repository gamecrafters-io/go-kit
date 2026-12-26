// Package ratelimit provides rejecting and delaying token-bucket middlewares.
package ratelimit

import (
	"context"
	"net/http"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// LimitError reports that a request exceeded the configured rate limit.
type LimitError struct{}

// Error returns a lowercase diagnostic string.
func (LimitError) Error() string {
	return "rate limit exceeded"
}

// StatusCode maps LimitError to HTTP 429 Too Many Requests.
func (LimitError) StatusCode() int {
	return http.StatusTooManyRequests
}

// ErrLimited is returned by NewErroring when a request is rejected.
var ErrLimited error = LimitError{}

// Allower reports whether a request may proceed immediately.
// *rate.Limiter from golang.org/x/time/rate satisfies Allower directly.
type Allower interface {
	Allow() bool
}

// AllowerFunc adapts a function to the Allower interface.
type AllowerFunc func() bool

// Allow calls f().
func (f AllowerFunc) Allow() bool {
	return f()
}

// Waiter blocks until a request is permitted to proceed or ctx is Done.
// *rate.Limiter from golang.org/x/time/rate satisfies Waiter directly.
type Waiter interface {
	Wait(ctx context.Context) error
}

// WaiterFunc adapts a function to the Waiter interface.
type WaiterFunc func(ctx context.Context) error

// Wait calls f(ctx).
func (f WaiterFunc) Wait(ctx context.Context) error {
	return f(ctx)
}

// NewErroring returns an endpoint.Middleware that rejects excess requests with
// ErrLimited (HTTP 429).
func NewErroring[Req, Resp any](limit Allower) endpoint.Middleware[Req, Resp] {
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			if !limit.Allow() {
				var zero Resp
				return zero, ErrLimited
			}
			return next(ctx, req)
		}
	}
}

// NewDelaying returns an endpoint.Middleware that throttles excess requests by
// waiting on limit.Wait(ctx).
func NewDelaying[Req, Resp any](limit Waiter) endpoint.Middleware[Req, Resp] {
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			if err := limit.Wait(ctx); err != nil {
				var zero Resp
				return zero, err
			}
			return next(ctx, req)
		}
	}
}
