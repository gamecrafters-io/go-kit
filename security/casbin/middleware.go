// Package casbin implements typed RBAC and ABAC authorization middlewares.
package casbin

import (
	"context"
	"errors"
	"net/http"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// ErrNilEnforcer indicates that a nil Enforcer was supplied to NewEnforcer.
var ErrNilEnforcer = errors.New("casbin enforcer is nil")

// ForbiddenError reports that policy evaluation denied access (HTTP 403).
type ForbiddenError struct{}

// Error returns a lowercase diagnostic string.
func (ForbiddenError) Error() string {
	return "forbidden"
}

// StatusCode maps ForbiddenError to HTTP 403 Forbidden.
func (ForbiddenError) StatusCode() int {
	return http.StatusForbidden
}

// ErrForbidden is returned when Enforcer.Enforce denies a request.
var ErrForbidden error = ForbiddenError{}

// Enforcer models the policy enforcement contract satisfied by *casbin.Enforcer
// and *casbin.SyncedEnforcer.
type Enforcer interface {
	Enforce(rvals ...any) (bool, error)
}

// PolicyExtractor derives the (subject, object, action) tuple from ctx and req.
type PolicyExtractor[Req any] func(ctx context.Context, req Req) (sub, obj, act string, err error)

// NewEnforcer returns an endpoint.Middleware that authorizes incoming requests
// against enforcer using tuples extracted by extract.
func NewEnforcer[Req, Resp any](enforcer Enforcer, extract PolicyExtractor[Req]) endpoint.Middleware[Req, Resp] {
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			var zero Resp
			if enforcer == nil {
				return zero, ErrNilEnforcer
			}
			sub, obj, act, err := extract(ctx, req)
			if err != nil {
				return zero, err
			}
			allowed, err := enforcer.Enforce(sub, obj, act)
			if err != nil {
				return zero, err
			}
			if !allowed {
				return zero, ErrForbidden
			}
			return next(ctx, req)
		}
	}
}
