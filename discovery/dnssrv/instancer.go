// Package dnssrv implements periodic DNS SRV service discovery.
package dnssrv

import (
	"context"
	"errors"
	"iter"
	"log/slog"
	"net"
	"strconv"
	"time"

	"github.com/gamecrafters-io/go-kit/discovery"
)

// ErrPortZero indicates that a DNS SRV record returned port 0.
var ErrPortZero = errors.New("dns srv record has port 0")

// LookupFunc resolves SRV records for name, matching net.DefaultResolver.LookupSRV.
type LookupFunc func(ctx context.Context, service, proto, name string) (string, []*net.SRV, error)

// Instancer periodically resolves a DNS SRV record and broadcasts host:port
// instances to Watch subscribers.
type Instancer struct {
	name   string
	ttl    time.Duration
	lookup LookupFunc
	logger *slog.Logger
	cache  *discovery.BroadcastCache
}

// Option configures an Instancer.
type Option func(*Instancer)

// WithLookup overrides the DNS SRV lookup function.
func WithLookup(fn LookupFunc) Option {
	return func(i *Instancer) {
		if fn != nil {
			i.lookup = fn
		}
	}
}

// NewInstancer constructs a DNS SRV Instancer for name polling every ttl.
// Call Run(ctx) to execute the refresh loop.
func NewInstancer(name string, ttl time.Duration, logger *slog.Logger, opts ...Option) *Instancer {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	inst := &Instancer{
		name:   name,
		ttl:    ttl,
		lookup: net.DefaultResolver.LookupSRV,
		logger: logger,
		cache:  discovery.NewBroadcastCache(),
	}
	for _, opt := range opts {
		opt(inst)
	}
	return inst
}

// Watch implements discovery.Instancer.
func (i *Instancer) Watch(ctx context.Context) iter.Seq[discovery.Event] {
	return i.cache.Watch(ctx)
}

// Refresh performs a single DNS SRV lookup and updates the internal cache.
func (i *Instancer) Refresh(ctx context.Context) {
	instances, err := i.resolve(ctx)
	if err != nil {
		i.logger.LogAttrs(ctx, slog.LevelWarn, "resolve dns srv", slog.String("name", i.name), slog.Any("err", err))
		i.cache.Update(discovery.Event{Err: err})
		return
	}
	i.cache.Update(discovery.Event{Instances: instances})
}

// Run resolves the SRV record immediately and then refreshes every ttl until
// ctx is canceled.
func (i *Instancer) Run(ctx context.Context) error {
	i.Refresh(ctx)
	ticker := time.NewTicker(i.ttl)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			i.Refresh(ctx)
		}
	}
}

func (i *Instancer) resolve(ctx context.Context) ([]string, error) {
	_, addrs, err := i.lookup(ctx, "", "", i.name)
	if err != nil {
		return nil, err
	}
	instances := make([]string, len(addrs))
	for idx, addr := range addrs {
		if addr.Port == 0 {
			return nil, ErrPortZero
		}
		instances[idx] = net.JoinHostPort(addr.Target, strconv.Itoa(int(addr.Port)))
	}
	return instances, nil
}
