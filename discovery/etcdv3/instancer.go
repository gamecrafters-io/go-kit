package etcdv3

import (
	"context"
	"iter"
	"log/slog"
	"sync"
	"time"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/resilience/backoff"
)

// Instancer watches an Etcd v3 keyspace prefix and broadcasts live service
// instance snapshots via Watch.
type Instancer struct {
	client  Client
	prefix  string
	backoff backoff.Strategy
	logger  *slog.Logger
	cache   *discovery.BroadcastCache
}

// Option configures an Instancer.
type Option func(*Instancer)

// WithBackoff overrides the backoff strategy used after watch stream errors.
func WithBackoff(b backoff.Strategy) Option {
	return func(i *Instancer) {
		if b != nil {
			i.backoff = b
		}
	}
}

// NewInstancer constructs an Etcd v3 Instancer for prefix. Call Run(ctx) to
// execute the watch loop.
func NewInstancer(c Client, prefix string, logger *slog.Logger, opts ...Option) *Instancer {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	inst := &Instancer{
		client:  c,
		prefix:  prefix,
		backoff: backoff.NewFullJitter(200*time.Millisecond, 10*time.Second),
		logger:  logger,
		cache:   discovery.NewBroadcastCache(),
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

// Run loads initial entries and watches prefix for updates until ctx is canceled.
func (i *Instancer) Run(ctx context.Context) error {
	i.refresh(ctx)

	notify := make(chan struct{}, 1)
	var wg sync.WaitGroup
	wg.Go(func() {
		attempt := 0
		for ctx.Err() == nil {
			err := i.client.WatchPrefix(ctx, i.prefix, notify)
			if ctx.Err() != nil {
				return
			}
			attempt++
			i.logger.LogAttrs(ctx, slog.LevelWarn, "etcd watch interrupted", slog.String("prefix", i.prefix), slog.Any("err", err))
			timer := time.NewTimer(max(i.backoff.Duration(attempt), time.Millisecond))
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			select {
			case notify <- struct{}{}:
			default:
			}
		}
	})

	defer wg.Wait()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-notify:
			i.refresh(ctx)
		}
	}
}

func (i *Instancer) refresh(ctx context.Context) {
	entries, err := i.client.GetEntries(ctx, i.prefix)
	if err != nil {
		i.logger.LogAttrs(ctx, slog.LevelWarn, "etcd get entries", slog.String("prefix", i.prefix), slog.Any("err", err))
		i.cache.Update(discovery.Event{Err: err})
		return
	}
	i.cache.Update(discovery.Event{Instances: entries})
}
