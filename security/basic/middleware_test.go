package basic_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/security/basic"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

func TestBasicAuthMiddleware(t *testing.T) {
	ep := endpoint.Use(
		func(_ context.Context, _ struct{}) (string, error) { return "secret", nil },
		basic.Middleware[struct{}, string]("alice", "s3cr3t", "Admin"),
	)
	srv := kithttp.NewServer(
		ep,
		kithttp.NopRequestDecoder[struct{}],
		kithttp.EncodeJSON[string](),
		kithttp.ServerBefore[struct{}, string](kithttp.PopulateRequestContext),
	)

	cases := []struct {
		name       string
		user       string
		pass       string
		setAuth    bool
		wantStatus int
	}{
		{name: "valid", user: "alice", pass: "s3cr3t", setAuth: true, wantStatus: http.StatusOK},
		{name: "wrong_password", user: "alice", pass: "wrong", setAuth: true, wantStatus: http.StatusUnauthorized},
		{name: "wrong_user", user: "bob", pass: "s3cr3t", setAuth: true, wantStatus: http.StatusUnauthorized},
		{name: "missing_header", setAuth: false, wantStatus: http.StatusUnauthorized},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/admin", nil)
			if tc.setAuth {
				req.SetBasicAuth(tc.user, tc.pass)
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("ServeHTTP(%s) status = %d, want %d", tc.name, rec.Code, tc.wantStatus)
			}
			if tc.wantStatus == http.StatusUnauthorized {
				if got := rec.Header().Get("Www-Authenticate"); got != `Basic realm="Admin"` {
					t.Errorf("Www-Authenticate = %q, want %q", got, `Basic realm="Admin"`)
				}
			}
		})
	}
}
