package transport_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"github.com/gamecrafters-io/go-kit/transport"
)

type traceKey struct{}

type captureHandler struct {
	level   slog.Level
	msg     string
	errAttr string
	traceID string
}

func (h *captureHandler) Enabled(context.Context, slog.Level) bool { return true }

func (h *captureHandler) Handle(ctx context.Context, r slog.Record) error {
	h.level = r.Level
	h.msg = r.Message
	if v, ok := ctx.Value(traceKey{}).(string); ok {
		h.traceID = v
	}
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "err" {
			h.errAttr = a.Value.String()
		}
		return true
	})
	return nil
}

func (h *captureHandler) WithAttrs([]slog.Attr) slog.Handler { return h }
func (h *captureHandler) WithGroup(string) slog.Handler      { return h }

func TestSlogErrorHandler(t *testing.T) {
	cap := &captureHandler{}
	h := transport.NewSlogErrorHandler(slog.New(cap))

	ctx := context.WithValue(t.Context(), traceKey{}, "trace-42")
	h.Handle(ctx, errors.New("broken pipe"))

	if cap.level != slog.LevelError {
		t.Errorf("Handle() level = %v, want %v", cap.level, slog.LevelError)
	}
	if cap.msg != "transport error" {
		t.Errorf("Handle() message = %q, want %q", cap.msg, "transport error")
	}
	if cap.errAttr != "broken pipe" {
		t.Errorf("Handle() err attr = %q, want %q", cap.errAttr, "broken pipe")
	}
	if cap.traceID != "trace-42" {
		t.Errorf("Handle() traceID = %q, want %q", cap.traceID, "trace-42")
	}
}

func TestSlogErrorHandlerNilLogger(t *testing.T) {
	h := transport.NewSlogErrorHandler(nil)
	h.Handle(t.Context(), errors.New("ignored"))
}

func TestErrorHandlerFunc(t *testing.T) {
	var got error
	fn := transport.ErrorHandlerFunc(func(_ context.Context, err error) {
		got = err
	})
	want := errors.New("decode header")
	fn.Handle(t.Context(), want)
	if !errors.Is(got, want) {
		t.Errorf("ErrorHandlerFunc.Handle() got = %v, want %v", got, want)
	}
}
