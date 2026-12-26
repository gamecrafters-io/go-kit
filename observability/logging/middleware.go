// Package logging provides log/slog context attribute propagation and endpoint
// execution logging middlewares.
package logging

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

type attrsKey struct{}

// WithAttrs returns a copy of ctx carrying additional slog.Attrs appended by
// ContextHandler.
func WithAttrs(ctx context.Context, attrs ...slog.Attr) context.Context {
	if len(attrs) == 0 {
		return ctx
	}
	existing := AttrsFromContext(ctx)
	combined := make([]slog.Attr, 0, len(existing)+len(attrs))
	combined = append(combined, existing...)
	combined = append(combined, attrs...)
	return context.WithValue(ctx, attrsKey{}, combined)
}

// AttrsFromContext returns a copy of the slog.Attrs stored in ctx.
func AttrsFromContext(ctx context.Context) []slog.Attr {
	v, ok := ctx.Value(attrsKey{}).([]slog.Attr)
	if !ok {
		return nil
	}
	return slices.Clone(v)
}

// ContextHandler wraps a slog.Handler and attaches any slog.Attrs stored in ctx
// via WithAttrs to each emitted slog.Record.
type ContextHandler struct {
	next slog.Handler
}

// NewContextHandler wraps next in a ContextHandler.
func NewContextHandler(next slog.Handler) *ContextHandler {
	if next == nil {
		next = slog.DiscardHandler
	}
	return &ContextHandler{next: next}
}

// Enabled delegates to the wrapped slog.Handler.
func (h *ContextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

// Handle appends context attributes to r before delegating to the wrapped handler.
func (h *ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if attrs := AttrsFromContext(ctx); len(attrs) > 0 {
		r = r.Clone()
		r.AddAttrs(attrs...)
	}
	return h.next.Handle(ctx, r)
}

// WithAttrs returns a new ContextHandler with attrs attached to the inner handler.
func (h *ContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &ContextHandler{next: h.next.WithAttrs(attrs)}
}

// WithGroup returns a new ContextHandler with name grouped on the inner handler.
func (h *ContextHandler) WithGroup(name string) slog.Handler {
	return &ContextHandler{next: h.next.WithGroup(name)}
}

// Middleware logs the completion of an Endpoint invocation (operation name,
// elapsed duration, and any domain Failer message) at level. Transport errors
// returned by next are left for caller/boundary error handlers to log once.
func Middleware[Req, Resp any](logger *slog.Logger, operation string, level slog.Level) endpoint.Middleware[Req, Resp] {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return func(next endpoint.Endpoint[Req, Resp]) endpoint.Endpoint[Req, Resp] {
		return func(ctx context.Context, req Req) (Resp, error) {
			start := time.Now()
			resp, err := next(ctx, req)
			if err != nil {
				return resp, err
			}
			if !logger.Enabled(ctx, level) {
				return resp, nil
			}
			attrs := []slog.Attr{
				slog.String("operation", operation),
				slog.Duration("duration", time.Since(start)),
			}
			if f, ok := any(resp).(endpoint.Failer); ok && f.Failed() != nil {
				attrs = append(attrs, slog.String("domain_error", f.Failed().Error()))
			}
			logger.LogAttrs(ctx, level, "endpoint completed", attrs...)
			return resp, nil
		}
	}
}
