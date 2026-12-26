package jwt_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	stdjwt "github.com/golang-jwt/jwt/v5"

	kitjwt "github.com/gamecrafters-io/go-kit/security/jwt"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

type userClaims struct {
	Role string `json:"role"`
	stdjwt.RegisteredClaims
}

func TestJWTSignerParserHTTPAndAlgorithmAllowlist(t *testing.T) {
	secret := []byte("0123456789abcdef0123456789abcdef")

	serverEP := kitjwt.NewParser[string, string](
		func(*stdjwt.Token) (any, error) { return secret, nil },
		[]string{stdjwt.SigningMethodHS256.Alg()},
		func() *userClaims { return &userClaims{} },
	)(func(ctx context.Context, req string) (string, error) {
		claims, ok := kitjwt.ClaimsFromContext[*userClaims](ctx)
		if !ok {
			return "", errors.New("claims missing")
		}
		return claims.Subject + ":" + claims.Role + ":" + req, nil
	})

	srv := kithttp.NewServer(
		serverEP,
		kithttp.DecodeJSON[string](),
		kithttp.EncodeJSON[string](),
		kithttp.ServerBefore[string, string](kitjwt.HTTPToContext()),
	)

	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	tgt, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q) unexpected error: %v", ts.URL, err)
	}

	rawClient := kithttp.NewClient(
		http.MethodPost,
		tgt,
		kithttp.EncodeJSONRequest[string](),
		kithttp.DecodeJSONResponse[string](),
		kithttp.SetClient[string, string](ts.Client()),
		kithttp.ClientBefore[string, string](kitjwt.ContextToHTTP()),
	).Endpoint()

	signedClient := kitjwt.NewSigner[string, string](
		"k1",
		secret,
		stdjwt.SigningMethodHS256,
		func(context.Context, string) stdjwt.Claims {
			return &userClaims{
				Role:      "editor",
				Subject:   "u-42",
				ExpiresAt: stdjwt.NewNumericDate(time.Now().Add(time.Hour)),
			}
		},
	)(rawClient)

	got, err := signedClient(t.Context(), "publish")
	if err != nil {
		t.Fatalf("signedClient() unexpected error: %v", err)
	}
	if got != "u-42:editor:publish" {
		t.Errorf("signedClient() = %q, want %q", got, "u-42:editor:publish")
	}

	// Verify algorithm confusion (HS384 rejected when only HS256 is allowed) maps to HTTP 401.
	hs384Token, err := stdjwt.NewWithClaims(stdjwt.SigningMethodHS384, &userClaims{Role: "admin"}).SignedString(secret)
	if err != nil {
		t.Fatalf("SignedString(HS384) unexpected error: %v", err)
	}
	_, algErr := serverEP(kitjwt.WithToken(t.Context(), hs384Token), "publish")
	if se, ok := errors.AsType[kithttp.StatusError](algErr); !ok || se.StatusCode() != http.StatusUnauthorized {
		t.Errorf("HS384 token error = %v, want StatusError 401", algErr)
	}
}
