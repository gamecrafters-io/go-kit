package discovery

import (
	"context"
	"io"
	"iter"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

// Event represents an updated snapshot of discovered service instances or an
// error from the discovery backend.
type Event struct {
	Instances []string
	Err       error
}

// Instancer yields service discovery events until ctx is canceled or the
// caller stops iterating. Implementations must be safe for concurrent Watch
// calls.
type Instancer interface {
	Watch(ctx context.Context) iter.Seq[Event]
}

// Factory converts an instance address (such as "host:port") into a typed
// Endpoint and an optional io.Closer invoked when the instance disappears.
type Factory[Req, Resp any] func(instance string) (endpoint.Endpoint[Req, Resp], io.Closer, error)

// Endpointer yields the currently active set of typed Endpoints.
type Endpointer[Req, Resp any] interface {
	Endpoints() ([]endpoint.Endpoint[Req, Resp], error)
}

// FixedEndpointer is a static slice of Endpoints implementing Endpointer.
type FixedEndpointer[Req, Resp any] []endpoint.Endpoint[Req, Resp]

// Endpoints returns the static slice of endpoints.
func (f FixedEndpointer[Req, Resp]) Endpoints() ([]endpoint.Endpoint[Req, Resp], error) {
	return f, nil
}
