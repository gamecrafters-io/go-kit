package lambda_test

import (
	"context"
	"errors"
	"testing"

	"github.com/gamecrafters-io/go-kit/transport/lambda"
)

func TestHandlerInvokeJSON(t *testing.T) {
	type event struct {
		UserID string `json:"userId"`
	}
	type result struct {
		Greeting string `json:"greeting"`
	}

	var finalized bool
	h := lambda.NewHandler(
		func(_ context.Context, ev event) (result, error) {
			if ev.UserID == "" {
				return result{}, errors.New("empty userId")
			}
			return result{Greeting: "hi " + ev.UserID}, nil
		},
		lambda.DecodeJSON[event](),
		lambda.EncodeJSON[result](),
		lambda.HandlerFinalizer[event, result](func(_ context.Context, _ []byte, _ error) {
			finalized = true
		}),
	)

	out, err := h.Invoke(t.Context(), []byte(`{"userId":"u-7"}`))
	if err != nil {
		t.Fatalf("Invoke() unexpected error: %v", err)
	}
	if got, want := string(out), `{"greeting":"hi u-7"}`; got != want {
		t.Errorf("Invoke() = %s, want %s", got, want)
	}
	if !finalized {
		t.Error("HandlerFinalizer was not called")
	}

	if _, err := h.Invoke(t.Context(), []byte(`{}`)); err == nil {
		t.Error("Invoke(empty) = nil error, want failure")
	}
}
