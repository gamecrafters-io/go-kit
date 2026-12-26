// Package transport provides shared contracts across network transports.
package transport

import (
	"context"
	"log/slog"
)

// ErrorHandler processes transport-level errors for diagnostic reporting at a
// protocol boundary.
type ErrorHandler interface {
	Handle(ctx context.Context, err error)
}

// ErrorHandlerFunc adapts an ordinary function to the ErrorHandler interface.
type ErrorHandlerFunc func(ctx context.Context, err error)

// Handle calls f(ctx, err).
func (f ErrorHandlerFunc) Handle(ctx context.Context, err error) {
	f(ctx, err)
}

// SlogErrorHandler logs transport errors to a structured slog.Logger.
type SlogErrorHandler struct {
	logger *slog.Logger
}

// NewSlogErrorHandler returns a SlogErrorHandler backed by logger.
// If logger is nil, all logged errors are discarded.
func NewSlogErrorHandler(logger *slog.Logger) *SlogErrorHandler {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &SlogErrorHandler{logger: logger}
}

// Handle logs err at error level with ctx so context-derived attributes such as
// trace identifiers propagate to the underlying slog.Handler.
func (h *SlogErrorHandler) Handle(ctx context.Context, err error) {
	h.logger.LogAttrs(ctx, slog.LevelError, "transport error", slog.Any("err", err))
}
