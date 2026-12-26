package jwt

import (
	"context"
	stdhttp "net/http"
	"strings"

	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

// HTTPToContext extracts a Bearer JWT from an incoming HTTP Authorization
// header into ctx.
func HTTPToContext() kithttp.RequestFunc {
	return func(ctx context.Context, r *stdhttp.Request) context.Context {
		tok, ok := ExtractBearerToken(r.Header.Get("Authorization"))
		if !ok {
			return ctx
		}
		return WithToken(ctx, tok)
	}
}

// ContextToHTTP writes the JWT stored in ctx onto an outgoing HTTP
// Authorization Bearer header.
func ContextToHTTP() kithttp.RequestFunc {
	return func(ctx context.Context, r *stdhttp.Request) context.Context {
		if hdr, ok := FormatBearerHeader(ctx); ok {
			r.Header.Set("Authorization", hdr)
		}
		return ctx
	}
}

// ExtractBearerToken parses "Bearer <token>" (case-insensitive scheme) and
// returns the raw token string.
func ExtractBearerToken(headerValue string) (string, bool) {
	scheme, rest, found := strings.Cut(strings.TrimSpace(headerValue), " ")
	if !found || !strings.EqualFold(scheme, "bearer") {
		return "", false
	}
	tok := strings.TrimSpace(rest)
	return tok, tok != ""
}

// FormatBearerHeader formats the JWT in ctx as "Bearer <token>".
func FormatBearerHeader(ctx context.Context) (string, bool) {
	tok, ok := TokenFromContext(ctx)
	if !ok {
		return "", false
	}
	return "Bearer " + tok, true
}
