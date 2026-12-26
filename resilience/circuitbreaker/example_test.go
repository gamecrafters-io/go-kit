package circuitbreaker_test

import (
	"context"
	"fmt"

	"github.com/sony/gobreaker/v2"

	"github.com/gamecrafters-io/go-kit/resilience/circuitbreaker"
)

func ExampleNewGobreaker() {
	cb := gobreaker.NewCircuitBreaker[string](gobreaker.Settings{Name: "rpc"})
	ep := circuitbreaker.NewGobreaker[string, string](cb)(
		func(_ context.Context, req string) (string, error) {
			return "ok:" + req, nil
		},
	)

	out, err := ep(context.Background(), "call")
	fmt.Println(out, err)

	// Output:
	// ok:call <nil>
}
