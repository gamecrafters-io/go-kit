package transport_test

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/gamecrafters-io/go-kit/transport"
)

func ExampleNewSlogErrorHandler() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			if a.Key == slog.TimeKey {
				return slog.Attr{}
			}
			return a
		},
	}))

	handler := transport.NewSlogErrorHandler(logger)
	handler.Handle(context.Background(), errors.New("invalid payload"))

	// Output:
	// level=ERROR msg="transport error" err="invalid payload"
}
