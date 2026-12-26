package logging_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/gamecrafters-io/go-kit/observability/logging"
)

type domainFailResp struct{ err error }

func (r domainFailResp) Failed() error { return r.err }

func TestContextHandlerAndMiddleware(t *testing.T) {
	var buf bytes.Buffer
	baseHandler := slog.NewTextHandler(&buf, &slog.HandlerOptions{
		Level: slog.LevelDebug,
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey || a.Key == "duration" {
				return slog.Attr{}
			}
			return a
		},
	})
	logger := slog.New(logging.NewContextHandler(baseHandler))

	ep := logging.Middleware[string, domainFailResp](logger, "order.Pay", slog.LevelInfo)(
		func(_ context.Context, _ string) (domainFailResp, error) {
			return domainFailResp{err: errors.New("card declined")}, nil
		},
	)

	ctx := logging.WithAttrs(t.Context(), slog.String("tenant", "acme"))
	if _, err := ep(ctx, "ord-1"); err != nil {
		t.Fatalf("ep() unexpected error: %v", err)
	}

	out := buf.String()
	for _, wantSub := range []string{`operation=order.Pay`, `domain_error="card declined"`, `tenant=acme`} {
		if !strings.Contains(out, wantSub) {
			t.Errorf("log output %q missing substring %q", out, wantSub)
		}
	}
}
