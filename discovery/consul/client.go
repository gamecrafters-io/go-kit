// Package consul provides HashiCorp Consul service registration and blocking-query discovery.
package consul

import (
	"context"

	consulapi "github.com/hashicorp/consul/api"
)

// Client abstracts the Consul Health and Agent endpoints used by Instancer and Registrar.
type Client interface {
	Service(ctx context.Context, service, tag string, passingOnly bool, q *consulapi.QueryOptions) ([]*consulapi.ServiceEntry, *consulapi.QueryMeta, error)
	Register(ctx context.Context, r *consulapi.AgentServiceRegistration) error
	Deregister(ctx context.Context, serviceID string) error
}

// ConsulClient adapts a *consulapi.Client to the Client interface.
type ConsulClient struct {
	raw *consulapi.Client
}

// NewClient wraps an existing *consulapi.Client.
func NewClient(raw *consulapi.Client) *ConsulClient {
	return &ConsulClient{raw: raw}
}

// Service queries Consul Health.Service with ctx bound to QueryOptions.
func (c *ConsulClient) Service(ctx context.Context, service, tag string, passingOnly bool, q *consulapi.QueryOptions) ([]*consulapi.ServiceEntry, *consulapi.QueryMeta, error) {
	if q == nil {
		q = &consulapi.QueryOptions{}
	}
	return c.raw.Health().Service(service, tag, passingOnly, q.WithContext(ctx))
}

// Register registers r with the local Consul agent.
func (c *ConsulClient) Register(ctx context.Context, r *consulapi.AgentServiceRegistration) error {
	opts := consulapi.ServiceRegisterOpts{}.WithContext(ctx)
	return c.raw.Agent().ServiceRegisterOpts(r, opts)
}

// Deregister removes serviceID from the local Consul agent.
func (c *ConsulClient) Deregister(ctx context.Context, serviceID string) error {
	q := (&consulapi.QueryOptions{}).WithContext(ctx)
	return c.raw.Agent().ServiceDeregisterOpts(serviceID, q)
}
