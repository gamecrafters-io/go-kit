package discovery

import "context"

// Registrar registers and deregisters a service instance with a discovery backend.
type Registrar interface {
	Register(ctx context.Context) error
	Deregister(ctx context.Context) error
}
