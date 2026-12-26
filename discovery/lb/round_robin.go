package lb

import (
	"sync/atomic"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/endpoint"
)

// RoundRobin selects endpoints sequentially using an atomic counter.
type RoundRobin[Req, Resp any] struct {
	s   discovery.Endpointer[Req, Resp]
	seq atomic.Uint64
}

// NewRoundRobin constructs a RoundRobin load balancer over s.
func NewRoundRobin[Req, Resp any](s discovery.Endpointer[Req, Resp]) *RoundRobin[Req, Resp] {
	return &RoundRobin[Req, Resp]{s: s}
}

// Endpoint returns the next endpoint in round-robin order.
func (rr *RoundRobin[Req, Resp]) Endpoint() (endpoint.Endpoint[Req, Resp], error) {
	endpoints, err := rr.s.Endpoints()
	if err != nil {
		return nil, err
	}
	if len(endpoints) == 0 {
		return nil, ErrNoEndpoints
	}
	idx := (rr.seq.Add(1) - 1) % uint64(len(endpoints))
	return endpoints[idx], nil
}
