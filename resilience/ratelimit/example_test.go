package ratelimit_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/gamecrafters-io/go-kit/resilience/ratelimit"
)

func ExampleNewErroring() {
	bucket := ratelimit.NewTokenBucket(1, 1)
	ep := ratelimit.NewErroring[string, string](bucket)(
		func(_ context.Context, req string) (string, error) {
			return "ok:" + req, nil
		},
	)

	first, _ := ep(context.Background(), "1")
	_, secondErr := ep(context.Background(), "2")
	fmt.Println(first, errors.Is(secondErr, ratelimit.ErrLimited))

	// Output:
	// ok:1 true
}
