package lb

import (
	"math/rand/v2"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/endpoint"
)

// Random selects endpoints uniformly at random using math/rand/v2.
type Random[Req, Resp any] struct {
	s discovery.Endpointer[Req, Resp]
}

// NewRandom constructs a concurrent-safe Random load balancer over s.
func NewRandom[Req, Resp any](s discovery.Endpointer[Req, Resp]) *Random[Req, Resp] {
	return &Random[Req, Resp]{s: s}
}

// Endpoint returns a pseudo-randomly selected endpoint from the pool.
func (r *Random[Req, Resp]) Endpoint() (endpoint.Endpoint[Req, Resp], error) {
	endpoints, err := r.s.Endpoints()
	if err != nil {
		return nil, err
	}
	if len(endpoints) == 0 {
		return nil, ErrNoEndpoints
	}
	return endpoints[rand.IntN(len(endpoints))], nil
}
