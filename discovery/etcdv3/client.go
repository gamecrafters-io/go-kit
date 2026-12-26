// Package etcdv3 provides Etcd v3 service registration and instance watching.
package etcdv3

import (
	"context"
	"errors"
	"sync"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// Service describes a service instance key/value entry and optional TTL in Etcd.
type Service struct {
	Key        string
	Value      string
	TTLSeconds int64
}

// Client abstracts the Etcd v3 operations used by Instancer and Registrar.
type Client interface {
	GetEntries(ctx context.Context, prefix string) ([]string, error)
	WatchPrefix(ctx context.Context, prefix string, notify chan<- struct{}) error
	Register(ctx context.Context, s Service) error
	Deregister(ctx context.Context, s Service) error
}

// EtcdClient adapts a *clientv3.Client to the Client interface.
type EtcdClient struct {
	raw    *clientv3.Client
	mu     sync.Mutex
	leases map[string]clientv3.LeaseID
}

// NewClient wraps an existing *clientv3.Client.
func NewClient(raw *clientv3.Client) *EtcdClient {
	return &EtcdClient{
		raw:    raw,
		leases: make(map[string]clientv3.LeaseID),
	}
}

// GetEntries retrieves all values stored under keyspace prefix.
func (c *EtcdClient) GetEntries(ctx context.Context, prefix string) ([]string, error) {
	resp, err := c.raw.Get(ctx, prefix, clientv3.WithPrefix())
	if err != nil {
		return nil, err
	}
	entries := make([]string, len(resp.Kvs))
	for i, kv := range resp.Kvs {
		entries[i] = string(kv.Value)
	}
	return entries, nil
}

// WatchPrefix watches prefix until ctx is canceled or the watch stream closes,
// signaling notify on every keyspace change.
func (c *EtcdClient) WatchPrefix(ctx context.Context, prefix string, notify chan<- struct{}) error {
	wch := c.raw.Watch(ctx, prefix, clientv3.WithPrefix())
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case wresp, ok := <-wch:
			if !ok {
				return errors.New("etcd watch channel closed")
			}
			if err := wresp.Err(); err != nil {
				return err
			}
			select {
			case notify <- struct{}{}:
			default:
			}
		}
	}
}

// Register puts s.Key -> s.Value into Etcd, attaching a kept-alive lease when
// s.TTLSeconds > 0.
func (c *EtcdClient) Register(ctx context.Context, s Service) error {
	if s.Key == "" || s.Value == "" {
		return errors.New("etcd service key and value must be non-empty")
	}
	if s.TTLSeconds <= 0 {
		_, err := c.raw.Put(ctx, s.Key, s.Value)
		return err
	}
	grantResp, err := c.raw.Grant(ctx, s.TTLSeconds)
	if err != nil {
		return err
	}
	if _, err := c.raw.Put(ctx, s.Key, s.Value, clientv3.WithLease(grantResp.ID)); err != nil {
		return err
	}
	kaCh, err := c.raw.KeepAlive(context.WithoutCancel(ctx), grantResp.ID)
	if err != nil {
		return err
	}
	// Drain keepalive responses until lease revocation closes kaCh.
	go func() {
		for range kaCh {
		}
	}()

	c.mu.Lock()
	c.leases[s.Key] = grantResp.ID
	c.mu.Unlock()
	return nil
}

// Deregister deletes s.Key and revokes any associated lease.
func (c *EtcdClient) Deregister(ctx context.Context, s Service) error {
	if s.Key == "" {
		return errors.New("etcd service key is empty")
	}
	_, delErr := c.raw.Delete(ctx, s.Key)

	c.mu.Lock()
	leaseID, hasLease := c.leases[s.Key]
	delete(c.leases, s.Key)
	c.mu.Unlock()

	if hasLease {
		_, revErr := c.raw.Revoke(ctx, leaseID)
		return errors.Join(delErr, revErr)
	}
	return delErr
}
