// Package circuitbreaker wraps sony/gobreaker/v2 generic circuit breakers as
// typed endpoint middlewares.
package circuitbreaker

import (
	"context"

	"github.com/sony/gobreaker/v2"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// NewGobreaker returns an endpoint.Middleware backed by cb. Domain failures
// carried via endpoint.Failer with a nil error return do not trip cb unless
// cb's Settings.IsSuccessful inspects them.
func NewGobreaker[Req, Resp any](cb *gobreaker.CircuitBreaker[Resp]) endpoint.Middleware[Req, Resp] {
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			return cb.Execute(func() (Resp, error) {
				return next(ctx, req)
			})
		}
	}
}
