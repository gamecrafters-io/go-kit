// Package basic implements constant-time HTTP Basic Authentication middlewares.
package basic

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"github.com/gamecrafters-io/go-kit/endpoint"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

// AuthError represents an HTTP 401 Basic Authentication challenge failure.
type AuthError struct {
	Realm string
}

// Error returns a lowercase diagnostic string.
func (AuthError) Error() string {
	return "unauthorized"
}

// StatusCode returns HTTP 401 Unauthorized.
func (AuthError) StatusCode() int {
	return http.StatusUnauthorized
}

// Headers returns the WWW-Authenticate challenge header for e.Realm.
func (e AuthError) Headers() http.Header {
	return http.Header{
		"X-Content-Type-Options": []string{"nosniff"},
		"Www-Authenticate":       []string{fmt.Sprintf("Basic realm=%q", e.Realm)},
	}
}

// Middleware returns an endpoint.Middleware that authenticates the HTTP Basic
// credentials stored in ctx by kithttp.PopulateRequestContext against
// requiredUser and requiredPassword in constant time.
func Middleware[Req, Resp any](requiredUser, requiredPassword, realm string) endpoint.Middleware[Req, Resp] {
	wantUserHash := sha256.Sum256([]byte(requiredUser))
	wantPassHash := sha256.Sum256([]byte(requiredPassword))

	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			var zero Resp
			rawAuth, ok := kithttp.AuthorizationFromContext(ctx)
			if !ok {
				return zero, AuthError{Realm: realm}
			}
			givenUser, givenPass, ok := parseBasicAuth(rawAuth)
			if !ok {
				return zero, AuthError{Realm: realm}
			}

			gotUserHash := sha256.Sum256(givenUser)
			gotPassHash := sha256.Sum256(givenPass)

			userMatch := subtle.ConstantTimeCompare(gotUserHash[:], wantUserHash[:])
			passMatch := subtle.ConstantTimeCompare(gotPassHash[:], wantPassHash[:])
			if (userMatch & passMatch) != 1 {
				return zero, AuthError{Realm: realm}
			}
			return next(ctx, req)
		}
	}
}

func parseBasicAuth(auth string) (user, pass []byte, ok bool) {
	raw, found := strings.CutPrefix(auth, "Basic ")
	if !found {
		return nil, nil, false
	}
	decoded, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, nil, false
	}
	user, pass, found = bytes.Cut(decoded, []byte{':'})
	if !found {
		return nil, nil, false
	}
	return user, pass, true
}
