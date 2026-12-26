// Package timeout bounds Endpoint execution duration with attributed cancellation causes.
package timeout

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// TimeoutError indicates that an Endpoint exceeded its configured deadline.
type TimeoutError struct{}

// Error returns a lowercase diagnostic string.
func (TimeoutError) Error() string {
	return "endpoint execution timed out"
}

// StatusCode maps TimeoutError to HTTP 504 Gateway Timeout.
func (TimeoutError) StatusCode() int {
	return http.StatusGatewayTimeout
}

// ErrTimedOut is the default cause recorded when Middleware's deadline expires.
var ErrTimedOut error = TimeoutError{}

// Middleware returns an endpoint.Middleware that cancels the child context after
// d with cause (defaulting to ErrTimedOut when cause is nil).
func Middleware[Req, Resp any](d time.Duration, cause error) endpoint.Middleware[Req, Resp] {
	if cause == nil {
		cause = ErrTimedOut
	}
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			callCtx, cancel := context.WithTimeoutCause(ctx, d, cause)
			defer cancel()

			resp, err := next(callCtx, req)
			if err != nil && errors.Is(err, context.DeadlineExceeded) && errors.Is(context.Cause(callCtx), cause) {
				var zero Resp
				return zero, cause
			}
			return resp, err
		}
	}
}
