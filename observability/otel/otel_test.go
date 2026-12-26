package otel_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/gamecrafters-io/go-kit/endpoint"
	kitotel "github.com/gamecrafters-io/go-kit/observability/otel"
	"github.com/gamecrafters-io/go-kit/resilience/retry"
	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

func TestEndToEndHTTPPropagationMetricsRetryEventsAndSlog(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	t.Cleanup(func() { _ = tp.Shutdown(context.Background()) })

	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	t.Cleanup(func() { _ = mp.Shutdown(context.Background()) })

	prop := propagation.TraceContext{}
	otelOpts := []kitotel.Option{
		kitotel.WithTracerProvider(tp),
		kitotel.WithMeterProvider(mp),
		kitotel.WithPropagators(prop),
	}

	var logBuf bytes.Buffer
	logger := slog.New(kitotel.NewTraceHandler(slog.NewTextHandler(&logBuf, nil)))

	serverEP := endpoint.Use(
		func(ctx context.Context, msg string) (string, error) {
			logger.InfoContext(ctx, "handling request", slog.String("msg", msg))
			return "ack:" + msg, nil
		},
		kitotel.Instrument[string, string]("echo.Handle", otelOpts...),
	)

	srv := kithttp.NewServer(
		serverEP,
		kithttp.DecodeJSON[string](),
		kithttp.EncodeJSON[string](),
		kitotel.HTTPServerOptions[string, string]("POST /echo", otelOpts...)...,
	)

	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)

	tgt, err := url.Parse(ts.URL)
	if err != nil {
		t.Fatalf("url.Parse(%q) unexpected error: %v", ts.URL, err)
	}

	clientOpts := append(
		[]kithttp.ClientOption[string, string]{kithttp.SetClient[string, string](ts.Client())},
		kitotel.HTTPClientOptions[string, string](otelOpts...)...,
	)
	rawClientEP := kithttp.NewClient(
		http.MethodPost,
		tgt,
		kithttp.EncodeJSONRequest[string](),
		kithttp.DecodeJSONResponse[string](),
		clientOpts...,
	).Endpoint()

	clientEP := kitotel.Instrument[string, string](
		"echo.ClientCall",
		append(otelOpts, kitotel.WithSpanKind(trace.SpanKindClient))...,
	)(rawClientEP)

	rootCtx, rootSpan := tp.Tracer("test").Start(t.Context(), "root.Operation")
	got, err := clientEP(rootCtx, "hello")
	rootSpan.End()
	if err != nil {
		t.Fatalf("clientEP() unexpected error: %v", err)
	}
	if got != "ack:hello" {
		t.Errorf("clientEP() = %q, want %q", got, "ack:hello")
	}

	wantTraceID := rootSpan.SpanContext().TraceID().String()
	if !strings.Contains(logBuf.String(), "trace_id="+wantTraceID) {
		t.Errorf("slog output %q missing propagated trace_id=%s", logBuf.String(), wantTraceID)
	}

	spans := exporter.GetSpans()
	if len(spans) < 4 {
		t.Fatalf("len(exported spans) = %d, want >= 4 (root, client, http server, endpoint)", len(spans))
	}
	for _, sp := range spans {
		if gotID := sp.SpanContext.TraceID().String(); gotID != wantTraceID {
			t.Errorf("span %q TraceID = %s, want %s", sp.Name, gotID, wantTraceID)
		}
	}

	// Verify retry.RetryError records attempt events on span.
	flakyEP := kitotel.TraceEndpoint[int, int]("flaky.Op", otelOpts...)(
		retry.Middleware[int, int](retry.Policy{MaxAttempts: 2})(
			func(_ context.Context, _ int) (int, error) {
				return 0, errors.New("transient failure")
			},
		),
	)
	_, _ = flakyEP(t.Context(), 1)

	var retryEvents int
	for _, sp := range exporter.GetSpans() {
		if sp.Name == "flaky.Op" {
			for _, ev := range sp.Events {
				if ev.Name == "retry.attempt_failed" {
					retryEvents++
				}
			}
		}
	}
	if retryEvents != 2 {
		t.Errorf("TraceEndpoint(flaky.Op) retry.attempt_failed events = %d, want 2", retryEvents)
	}

	var rm metricdata.ResourceMetrics
	if err := reader.Collect(t.Context(), &rm); err != nil {
		t.Fatalf("reader.Collect() unexpected error: %v", err)
	}
	if len(rm.ScopeMetrics) == 0 || len(rm.ScopeMetrics[0].Metrics) < 2 {
		t.Errorf("collected metrics = %+v, want rpc.call.count and rpc.call.duration", rm)
	}
}
