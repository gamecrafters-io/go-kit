// Package endpoint defines typed RPC endpoint and middleware abstractions.
package endpoint

import (
	"context"
	"slices"
)

// Endpoint represents a single typed RPC method on either a client or a server.
type Endpoint[Req, Resp any] func(ctx context.Context, req Req) (Resp, error)

// Middleware wraps an Endpoint to add cross-cutting behavior.
type Middleware[Req, Resp any] func(Endpoint[Req, Resp]) Endpoint[Req, Resp]

// Chain composes middlewares from outer to inner in declaration order.
// An empty middleware list returns an identity Middleware.
func Chain[Req, Resp any](mws ...Middleware[Req, Resp]) Middleware[Req, Resp] {
	return func(next Endpoint[Req, Resp]) Endpoint[Req, Resp] {
		for _, mw := range slices.Backward(mws) {
			next = mw(next)
		}
		return next
	}
}

// Use applies mws around ep in declaration order and returns the wrapped Endpoint.
func Use[Req, Resp any](ep Endpoint[Req, Resp], mws ...Middleware[Req, Resp]) Endpoint[Req, Resp] {
	return Chain(mws...)(ep)
}

// Failer reports a domain-level failure carried inside a normal RPC response.
// Transports and observability middlewares inspect Failer to distinguish
// business rejections from infrastructure errors.
type Failer interface {
	Failed() error
}
