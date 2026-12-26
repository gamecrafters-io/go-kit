package otel

import (
	"context"
	"errors"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/resilience/retry"
)

const instrumentationName = "github.com/gamecrafters-io/go-kit/observability/otel"

type config struct {
	tracerProvider      trace.TracerProvider
	meterProvider       metric.MeterProvider
	propagators         propagation.TextMapPropagator
	spanKind            trace.SpanKind
	attributes          []attribute.KeyValue
	ignoreBusinessError bool
}

func newConfig(opts []Option) config {
	cfg := config{
		tracerProvider: otel.GetTracerProvider(),
		meterProvider:  otel.GetMeterProvider(),
		propagators:    otel.GetTextMapPropagator(),
		spanKind:       trace.SpanKindInternal,
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	return cfg
}

// Option configures OpenTelemetry middlewares and transport hooks.
type Option func(*config)

// WithTracerProvider overrides the trace.TracerProvider used to create spans.
func WithTracerProvider(tp trace.TracerProvider) Option {
	return func(c *config) {
		if tp != nil {
			c.tracerProvider = tp
		}
	}
}

// WithMeterProvider overrides the metric.MeterProvider used to record RPC metrics.
func WithMeterProvider(mp metric.MeterProvider) Option {
	return func(c *config) {
		if mp != nil {
			c.meterProvider = mp
		}
	}
}

// WithPropagators overrides the TextMapPropagator used on transport headers.
func WithPropagators(p propagation.TextMapPropagator) Option {
	return func(c *config) {
		if p != nil {
			c.propagators = p
		}
	}
}

// WithSpanKind sets the trace.SpanKind recorded on created endpoint spans.
func WithSpanKind(kind trace.SpanKind) Option {
	return func(c *config) { c.spanKind = kind }
}

// WithAttributes attaches static attributes to created spans and metric points.
func WithAttributes(attrs ...attribute.KeyValue) Option {
	return func(c *config) { c.attributes = append(c.attributes, attrs...) }
}

// WithIgnoreBusinessError prevents endpoint.Failer responses from marking spans
// with codes.Error.
func WithIgnoreBusinessError(ignore bool) Option {
	return func(c *config) { c.ignoreBusinessError = ignore }
}

// TraceEndpoint wraps an Endpoint in an OpenTelemetry span named operation,
// recording retry events from retry.RetryError and domain failures from
// endpoint.Failer.
func TraceEndpoint[Req, Resp any](operation string, opts ...Option) endpoint.Middleware[Req, Resp] {
	cfg := newConfig(opts)
	tracer := cfg.tracerProvider.Tracer(instrumentationName)

	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			startOpts := []trace.SpanStartOption{
				trace.WithSpanKind(cfg.spanKind),
			}
			if len(cfg.attributes) > 0 {
				startOpts = append(startOpts, trace.WithAttributes(cfg.attributes...))
			}

			ctx, span := tracer.Start(ctx, operation, startOpts...)
			defer span.End()

			resp, err := next(ctx, req)
			if err != nil {
				if retryErr, ok := errors.AsType[retry.RetryError](err); ok {
					for i, attemptErr := range retryErr.Errors {
						span.AddEvent("retry.attempt_failed", trace.WithAttributes(
							attribute.Int("retry.attempt", i+1),
							attribute.String("retry.error", attemptErr.Error()),
						))
					}
				}
				span.RecordError(err)
				span.SetStatus(codes.Error, err.Error())
				return resp, err
			}

			if f, ok := any(resp).(endpoint.Failer); ok && f.Failed() != nil {
				domErr := f.Failed()
				span.SetAttributes(attribute.String("rpc.domain_error", domErr.Error()))
				if !cfg.ignoreBusinessError {
					span.RecordError(domErr)
					span.SetStatus(codes.Error, domErr.Error())
					return resp, nil
				}
			}

			span.SetStatus(codes.Ok, "")
			return resp, nil
		}
	}
}

// RecordMetrics wraps an Endpoint to record rpc.call.count and rpc.call.duration
// (in seconds) to the configured OpenTelemetry MeterProvider.
func RecordMetrics[Req, Resp any](operation string, opts ...Option) endpoint.Middleware[Req, Resp] {
	cfg := newConfig(opts)
	meter := cfg.meterProvider.Meter(instrumentationName)
	callCounter, _ := meter.Int64Counter(
		"rpc.call.count",
		metric.WithDescription("Total number of RPC endpoint invocations."),
	)
	callDuration, _ := meter.Float64Histogram(
		"rpc.call.duration",
		metric.WithUnit("s"),
		metric.WithDescription("Duration of RPC endpoint invocations in seconds."),
	)

	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			start := time.Now()
			resp, err := next(ctx, req)
			elapsed := time.Since(start).Seconds()

			status := "ok"
			if err != nil {
				status = "error"
			} else if f, ok := any(resp).(endpoint.Failer); ok && f.Failed() != nil && !cfg.ignoreBusinessError {
				status = "domain_error"
			}

			attrs := make([]attribute.KeyValue, 0, len(cfg.attributes)+2)
			attrs = append(attrs, cfg.attributes...)
			attrs = append(attrs,
				attribute.String("rpc.operation", operation),
				attribute.String("rpc.status", status),
			)
			opt := metric.WithAttributes(attrs...)
			if callCounter != nil {
				callCounter.Add(ctx, 1, opt)
			}
			if callDuration != nil {
				callDuration.Record(ctx, elapsed, opt)
			}
			return resp, err
		}
	}
}

// Instrument composes TraceEndpoint and RecordMetrics into a single Middleware.
func Instrument[Req, Resp any](operation string, opts ...Option) endpoint.Middleware[Req, Resp] {
	return endpoint.Chain(
		TraceEndpoint[Req, Resp](operation, opts...),
		RecordMetrics[Req, Resp](operation, opts...),
	)
}
