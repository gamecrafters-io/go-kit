// Package jwt implements typed JWT v5 signing and verification middlewares.
package jwt

import (
	"context"
	"errors"
	"net/http"

	stdjwt "github.com/golang-jwt/jwt/v5"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

type (
	tokenKey  struct{}
	claimsKey struct{}
)

// Sentinel errors returned wrapped inside AuthError (HTTP 401).
var (
	ErrTokenContextMissing = errors.New("jwt token missing from context")
	ErrEmptyValidMethods   = errors.New("jwt valid signing methods allowlist is empty")
	ErrTokenInvalid        = errors.New("jwt token is invalid")
)

// AuthError wraps JWT validation failures and maps them to HTTP 401 Unauthorized.
type AuthError struct {
	Cause error
}

// Error returns the underlying cause message.
func (e AuthError) Error() string {
	if e.Cause == nil {
		return "jwt unauthorized"
	}
	return e.Cause.Error()
}

// Unwrap returns e.Cause for errors.Is and errors.AsType inspection.
func (e AuthError) Unwrap() error {
	return e.Cause
}

// StatusCode maps AuthError to HTTP 401 Unauthorized.
func (AuthError) StatusCode() int {
	return http.StatusUnauthorized
}

// WithToken returns a copy of ctx storing a raw encoded JWT string.
func WithToken(ctx context.Context, token string) context.Context {
	return context.WithValue(ctx, tokenKey{}, token)
}

// TokenFromContext extracts the raw encoded JWT string from ctx.
func TokenFromContext(ctx context.Context) (string, bool) {
	tok, ok := ctx.Value(tokenKey{}).(string)
	return tok, ok && tok != ""
}

// WithClaims returns a copy of ctx storing verified JWT claims.
func WithClaims(ctx context.Context, claims stdjwt.Claims) context.Context {
	return context.WithValue(ctx, claimsKey{}, claims)
}

// ClaimsFromContext retrieves typed JWT claims of type C from ctx.
func ClaimsFromContext[C stdjwt.Claims](ctx context.Context) (C, bool) {
	c, ok := ctx.Value(claimsKey{}).(C)
	return c, ok
}

// NewSigner returns an endpoint.Middleware that signs claims produced by
// claimsFor using method and key, storing the signed token string in ctx.
func NewSigner[Req, Resp any](kid string, key any, method stdjwt.SigningMethod, claimsFor func(context.Context, Req) stdjwt.Claims) endpoint.Middleware[Req, Resp] {
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			var zero Resp
			tok := stdjwt.NewWithClaims(method, claimsFor(ctx, req))
			if kid != "" {
				tok.Header["kid"] = kid
			}
			signed, err := tok.SignedString(key)
			if err != nil {
				return zero, err
			}
			return next(WithToken(ctx, signed), req)
		}
	}
}

// NewParser returns an endpoint.Middleware that verifies the JWT in ctx against
// keyFunc and the mandatory validMethods algorithm allowlist, storing verified
// claims of type C in ctx.
func NewParser[Req, Resp any, C stdjwt.Claims](keyFunc stdjwt.Keyfunc, validMethods []string, newClaims func() C) endpoint.Middleware[Req, Resp] {
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			var zero Resp
			if len(validMethods) == 0 {
				return zero, AuthError{Cause: ErrEmptyValidMethods}
			}
			tokenString, ok := TokenFromContext(ctx)
			if !ok {
				return zero, AuthError{Cause: ErrTokenContextMissing}
			}

			claims := newClaims()
			tok, err := stdjwt.ParseWithClaims(
				tokenString,
				claims,
				keyFunc,
				stdjwt.WithValidMethods(validMethods),
			)
			if err != nil {
				return zero, AuthError{Cause: err}
			}
			if !tok.Valid {
				return zero, AuthError{Cause: ErrTokenInvalid}
			}
			return next(WithClaims(ctx, claims), req)
		}
	}
}
