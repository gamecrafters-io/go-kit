package retry_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/gamecrafters-io/go-kit/resilience/retry"
)

func ExampleMiddleware() {
	attempts := 0
	ep := retry.Middleware[string, string](retry.Policy{MaxAttempts: 3})(
		func(_ context.Context, req string) (string, error) {
			attempts++
			if attempts < 3 {
				return "", errors.New("temporary failure")
			}
			return "done:" + req, nil
		},
	)

	out, err := ep(context.Background(), "task")
	fmt.Println(out, err, attempts)

	// Output:
	// done:task <nil> 3
}
