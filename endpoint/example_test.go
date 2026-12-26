package endpoint_test

import (
	"context"
	"fmt"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

func ExampleChain() {
	annotate := func(label string) endpoint.Middleware[string, string] {
		return func(next endpoint.Endpoint[string, string]) endpoint.Endpoint[string, string] {
			return func(ctx context.Context, req string) (string, error) {
				fmt.Println(label, "pre")
				defer fmt.Println(label, "post")
				return next(ctx, req)
			}
		}
	}

	ep := endpoint.Use(
		func(_ context.Context, req string) (string, error) {
			fmt.Println("handle", req)
			return "done", nil
		},
		annotate("outer"),
		annotate("inner"),
	)

	resp, _ := ep(context.Background(), "job")
	fmt.Println("result:", resp)

	// Output:
	// outer pre
	// inner pre
	// handle job
	// inner post
	// outer post
	// result: done
}
