package consul

import (
	"context"
	"log/slog"

	consulapi "github.com/hashicorp/consul/api"
)

// Registrar registers and deregisters a Consul AgentServiceRegistration.
type Registrar struct {
	client       Client
	registration *consulapi.AgentServiceRegistration
	logger       *slog.Logger
}

// NewRegistrar constructs a Registrar for registration over client.
func NewRegistrar(client Client, registration *consulapi.AgentServiceRegistration, logger *slog.Logger) *Registrar {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Registrar{
		client:       client,
		registration: registration,
		logger:       logger,
	}
}

// Register registers the configured service with Consul.
func (r *Registrar) Register(ctx context.Context) error {
	if err := r.client.Register(ctx, r.registration); err != nil {
		r.logger.LogAttrs(ctx, slog.LevelError, "consul register failed", slog.String("id", r.registration.ID), slog.Any("err", err))
		return err
	}
	return nil
}

// Deregister removes the configured service ID from Consul.
func (r *Registrar) Deregister(ctx context.Context) error {
	id := r.registration.ID
	if id == "" {
		id = r.registration.Name
	}
	if err := r.client.Deregister(ctx, id); err != nil {
		r.logger.LogAttrs(ctx, slog.LevelError, "consul deregister failed", slog.String("id", id), slog.Any("err", err))
		return err
	}
	return nil
}
