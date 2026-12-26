package otel_test

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strings"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	kitotel "github.com/gamecrafters-io/go-kit/observability/otel"
)

func ExampleNewTraceHandler() {
	tp := sdktrace.NewTracerProvider()
	defer func() { _ = tp.Shutdown(context.Background()) }()

	var buf bytes.Buffer
	base := slog.NewTextHandler(&buf, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	})
	logger := slog.New(kitotel.NewTraceHandler(base))

	ctx, span := tp.Tracer("example").Start(context.Background(), "op")
	logger.InfoContext(ctx, "hello")
	span.End()

	fmt.Println(strings.Contains(buf.String(), "trace_id="))

	// Output:
	// true
}
