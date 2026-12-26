package endpoint_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

func TestChainOrder(t *testing.T) {
	var trace []string
	record := func(name string) endpoint.Middleware[int, int] {
		return func(next endpoint.Endpoint[int, int]) endpoint.Endpoint[int, int] {
			return func(ctx context.Context, req int) (int, error) {
				trace = append(trace, name+":pre")
				resp, err := next(ctx, req)
				trace = append(trace, name+":post")
				return resp, err
			}
		}
	}
	base := func(_ context.Context, req int) (int, error) {
		trace = append(trace, "endpoint")
		return req * 2, nil
	}

	ep := endpoint.Chain(
		record("first"),
		record("second"),
		record("third"),
	)(base)

	got, err := ep(t.Context(), 21)
	if err != nil {
		t.Fatalf("Chain()(21) unexpected error: %v", err)
	}
	if got != 42 {
		t.Errorf("Chain()(21) = %d, want 42", got)
	}
	wantTrace := []string{
		"first:pre",
		"second:pre",
		"third:pre",
		"endpoint",
		"third:post",
		"second:post",
		"first:post",
	}
	if !slices.Equal(trace, wantTrace) {
		t.Errorf("Chain() trace = %v, want %v", trace, wantTrace)
	}
}

func TestChainEmpty(t *testing.T) {
	base := func(_ context.Context, req string) (string, error) {
		return "ok:" + req, nil
	}
	ep := endpoint.Use(base)

	got, err := ep(t.Context(), "ping")
	if err != nil {
		t.Fatalf("Use(base)(\"ping\") unexpected error: %v", err)
	}
	if got != "ok:ping" {
		t.Errorf("Use(base)(\"ping\") = %q, want %q", got, "ok:ping")
	}
}

type failResponse struct {
	err error
}

func (r failResponse) Failed() error {
	return r.err
}

func TestFailer(t *testing.T) {
	errDomain := errors.New("insufficient funds")
	ep := func(_ context.Context, _ struct{}) (failResponse, error) {
		return failResponse{err: errDomain}, nil
	}

	resp, err := ep(t.Context(), struct{}{})
	if err != nil {
		t.Fatalf("ep() unexpected transport error: %v", err)
	}
	var f endpoint.Failer = resp
	if !errors.Is(f.Failed(), errDomain) {
		t.Errorf("resp.Failed() = %v, want %v", f.Failed(), errDomain)
	}
}

func BenchmarkChain(b *testing.B) {
	passthrough := func(next endpoint.Endpoint[int, int]) endpoint.Endpoint[int, int] {
		return func(ctx context.Context, req int) (int, error) {
			return next(ctx, req+1)
		}
	}
	base := func(_ context.Context, req int) (int, error) {
		return req, nil
	}
	ep := endpoint.Use(base, passthrough, passthrough, passthrough)
	ctx := b.Context()

	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		if _, err := ep(ctx, 1); err != nil {
			b.Fatalf("ep(1) unexpected error: %v", err)
		}
	}
}
