package consul

import (
	"context"
	"iter"
	"log/slog"
	"net"
	"slices"
	"strconv"
	"time"

	consulapi "github.com/hashicorp/consul/api"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/resilience/backoff"
)

// Instancer executes Consul blocking queries for a service and broadcasts
// healthy host:port instances via Watch.
type Instancer struct {
	client      Client
	service     string
	tags        []string
	passingOnly bool
	backoff     backoff.Strategy
	logger      *slog.Logger
	cache       *discovery.BroadcastCache
}

// Option configures an Instancer.
type Option func(*Instancer)

// WithBackoff overrides the retry backoff strategy after Consul query failures.
func WithBackoff(b backoff.Strategy) Option {
	return func(i *Instancer) {
		if b != nil {
			i.backoff = b
		}
	}
}

// NewInstancer constructs a Consul Instancer for service filtered by tags and
// passingOnly health status. Call Run(ctx) to start the blocking-query loop.
func NewInstancer(c Client, service string, tags []string, passingOnly bool, logger *slog.Logger, opts ...Option) *Instancer {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	inst := &Instancer{
		client:      c,
		service:     service,
		tags:        slices.Clone(tags),
		passingOnly: passingOnly,
		backoff:     backoff.NewFullJitter(200*time.Millisecond, 10*time.Second),
		logger:      logger,
		cache:       discovery.NewBroadcastCache(),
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

// Run performs Consul blocking queries (advancing WaitIndex) until ctx is canceled.
func (i *Instancer) Run(ctx context.Context) error {
	var (
		lastIndex uint64
		attempt   int
	)
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		instances, nextIndex, err := i.fetchInstances(ctx, lastIndex)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			attempt++
			i.logger.LogAttrs(ctx, slog.LevelWarn, "consul query failed", slog.String("service", i.service), slog.Any("err", err))
			i.cache.Update(discovery.Event{Err: err})

			timer := time.NewTimer(max(i.backoff.Duration(attempt), time.Millisecond))
			select {
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			case <-timer.C:
			}
			continue
		}

		attempt = 0
		if nextIndex < lastIndex {
			lastIndex = 0
		} else {
			lastIndex = nextIndex
		}
		i.cache.Update(discovery.Event{Instances: instances})
	}
}

func (i *Instancer) fetchInstances(ctx context.Context, waitIndex uint64) ([]string, uint64, error) {
	var firstTag string
	if len(i.tags) > 0 {
		firstTag = i.tags[0]
	}
	entries, meta, err := i.client.Service(ctx, i.service, firstTag, i.passingOnly, &consulapi.QueryOptions{
		WaitIndex: waitIndex,
	})
	if err != nil {
		return nil, 0, err
	}

	var instances []string
	for _, entry := range entries {
		if entry == nil || entry.Service == nil {
			continue
		}
		if len(i.tags) > 1 && !hasAllTags(entry.Service.Tags, i.tags[1:]) {
			continue
		}
		addr := entry.Service.Address
		if addr == "" && entry.Node != nil {
			addr = entry.Node.Address
		}
		instances = append(instances, net.JoinHostPort(addr, strconv.Itoa(entry.Service.Port)))
	}
	var idx uint64
	if meta != nil {
		idx = meta.LastIndex
	}
	return instances, idx, nil
}

func hasAllTags(have, required []string) bool {
	for _, req := range required {
		if !slices.Contains(have, req) {
			return false
		}
	}
	return true
}
