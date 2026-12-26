package otel

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	kithttp "github.com/gamecrafters-io/go-kit/transport/http"
)

type httpServerSpanKey struct{}

// HTTPToContext extracts W3C trace context from incoming HTTP headers into ctx.
func HTTPToContext(opts ...Option) kithttp.RequestFunc {
	cfg := newConfig(opts)
	return func(ctx context.Context, r *http.Request) context.Context {
		return cfg.propagators.Extract(ctx, propagation.HeaderCarrier(r.Header))
	}
}

// ContextToHTTP injects the active trace context from ctx into outgoing HTTP headers.
func ContextToHTTP(opts ...Option) kithttp.RequestFunc {
	cfg := newConfig(opts)
	return func(ctx context.Context, r *http.Request) context.Context {
		cfg.propagators.Inject(ctx, propagation.HeaderCarrier(r.Header))
		return ctx
	}
}

// HTTPServerOptions returns ServerBefore and ServerFinalizer options that
// extract incoming trace headers, manage a server Span named operation, and
// record HTTP status attributes.
func HTTPServerOptions[Req, Resp any](operation string, opts ...Option) []kithttp.ServerOption[Req, Resp] {
	cfg := newConfig(opts)
	tracer := cfg.tracerProvider.Tracer(instrumentationName)

	before := func(ctx context.Context, r *http.Request) context.Context {
		ctx = cfg.propagators.Extract(ctx, propagation.HeaderCarrier(r.Header))
		ctx, span := tracer.Start(
			ctx,
			operation,
			trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(
				attribute.String("http.request.method", r.Method),
				attribute.String("url.path", r.URL.Path),
			),
		)
		return context.WithValue(ctx, httpServerSpanKey{}, span)
	}

	finalizer := func(ctx context.Context, info kithttp.FinalizerInfo, _ *http.Request) {
		span, ok := ctx.Value(httpServerSpanKey{}).(trace.Span)
		if !ok || span == nil {
			return
		}
		span.SetAttributes(
			attribute.Int("http.response.status_code", info.StatusCode),
			attribute.Int64("http.response.body.size", info.BytesWritten),
		)
		if info.Err != nil {
			span.RecordError(info.Err)
		}
		if info.StatusCode >= 500 {
			span.SetStatus(codes.Error, http.StatusText(info.StatusCode))
		}
		span.End()
	}

	return []kithttp.ServerOption[Req, Resp]{
		kithttp.ServerBefore[Req, Resp](before),
		kithttp.ServerFinalizer[Req, Resp](finalizer),
	}
}

// HTTPClientOptions returns ClientBefore options that inject outgoing trace
// context headers onto HTTP requests.
func HTTPClientOptions[Req, Resp any](opts ...Option) []kithttp.ClientOption[Req, Resp] {
	return []kithttp.ClientOption[Req, Resp]{
		kithttp.ClientBefore[Req, Resp](ContextToHTTP(opts...)),
	}
}
