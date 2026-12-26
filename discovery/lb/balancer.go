// Package lb implements client-side load balancers over discovery.Endpointer.
package lb

import (
	"errors"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// ErrNoEndpoints indicates that an Endpointer currently holds zero healthy endpoints.
var ErrNoEndpoints = errors.New("no endpoints available")

// Balancer selects a single typed Endpoint from a pool according to a heuristic.
type Balancer[Req, Resp any] interface {
	Endpoint() (endpoint.Endpoint[Req, Resp], error)
}
