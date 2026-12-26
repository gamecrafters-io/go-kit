package etcdv3

import (
	"context"
	"log/slog"
)

// Registrar registers and deregisters an Etcd v3 Service instance.
type Registrar struct {
	client  Client
	service Service
	logger  *slog.Logger
}

// NewRegistrar constructs a Registrar for service over client.
func NewRegistrar(client Client, service Service, logger *slog.Logger) *Registrar {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Registrar{
		client:  client,
		service: service,
		logger:  logger,
	}
}

// Register puts the configured Service entry into Etcd.
func (r *Registrar) Register(ctx context.Context) error {
	if err := r.client.Register(ctx, r.service); err != nil {
		r.logger.LogAttrs(ctx, slog.LevelError, "etcd register failed", slog.String("key", r.service.Key), slog.Any("err", err))
		return err
	}
	return nil
}

// Deregister removes the configured Service entry from Etcd.
func (r *Registrar) Deregister(ctx context.Context) error {
	if err := r.client.Deregister(ctx, r.service); err != nil {
		r.logger.LogAttrs(ctx, slog.LevelError, "etcd deregister failed", slog.String("key", r.service.Key), slog.Any("err", err))
		return err
	}
	return nil
}
