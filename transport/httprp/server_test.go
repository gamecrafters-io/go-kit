package httprp_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gamecrafters-io/go-kit/transport/httprp"
)

func TestReverseProxyForwardsHeaders(t *testing.T) {
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, r.Header.Get("X-Proxy-Tag")+":"+r.URL.Path)
	}))
	t.Cleanup(backend.Close)

	baseURL, err := url.Parse(backend.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q) unexpected error: %v", backend.URL, err)
	}

	proxy := httprp.NewServer(
		baseURL,
		httprp.ServerBefore(func(ctx context.Context, r *http.Request) context.Context {
			r.Header.Set("X-Proxy-Tag", "edge")
			return ctx
		}),
	)

	req := httptest.NewRequest(http.MethodGet, "/v1/ping", nil)
	rec := httptest.NewRecorder()
	proxy.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("ServeHTTP() status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got, want := rec.Body.String(), "edge:/v1/ping"; got != want {
		t.Errorf("ServeHTTP() body = %q, want %q", got, want)
	}
}
