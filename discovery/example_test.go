package discovery_test

import (
	"context"
	"fmt"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/discovery/lb"
)

func ExampleNewEndpointCache() {
	fixed := discovery.FixedEndpointer[string, string]{
		func(_ context.Context, req string) (string, error) { return "node-1:" + req, nil },
		func(_ context.Context, req string) (string, error) { return "node-2:" + req, nil },
	}

	balancer := lb.NewRoundRobin[string, string](fixed)
	for range 2 {
		ep, _ := balancer.Endpoint()
		out, _ := ep(context.Background(), "ping")
		fmt.Println(out)
	}

	// Output:
	// node-1:ping
	// node-2:ping
}
