package otel

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel/trace"
)

// TraceHandler wraps a slog.Handler and appends trace_id and span_id attributes
// whenever ctx carries a valid OpenTelemetry SpanContext.
type TraceHandler struct {
	next slog.Handler
}

// NewTraceHandler wraps next in a TraceHandler.
func NewTraceHandler(next slog.Handler) *TraceHandler {
	if next == nil {
		next = slog.DiscardHandler
	}
	return &TraceHandler{next: next}
}

// Enabled delegates to the wrapped slog.Handler.
func (h *TraceHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

// Handle enriches r with trace_id and span_id from ctx before delegating.
func (h *TraceHandler) Handle(ctx context.Context, r slog.Record) error {
	sc := trace.SpanFromContext(ctx).SpanContext()
	if sc.IsValid() {
		r = r.Clone()
		r.AddAttrs(
			slog.String("trace_id", sc.TraceID().String()),
			slog.String("span_id", sc.SpanID().String()),
		)
	}
	return h.next.Handle(ctx, r)
}

// WithAttrs returns a new TraceHandler with attrs applied to the inner handler.
func (h *TraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &TraceHandler{next: h.next.WithAttrs(attrs)}
}

// WithGroup returns a new TraceHandler with name grouped on the inner handler.
func (h *TraceHandler) WithGroup(name string) slog.Handler {
	return &TraceHandler{next: h.next.WithGroup(name)}
}
