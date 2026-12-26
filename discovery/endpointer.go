package discovery

import (
	"context"
	"io"
	"log/slog"
	"maps"
	"slices"
	"sync/atomic"
	"time"

	"github.com/gamecrafters-io/go-kit/endpoint"
)

type endpointEntry[Req, Resp any] struct {
	ep     endpoint.Endpoint[Req, Resp]
	closer io.Closer
}

type endpointSnapshot[Req, Resp any] struct {
	endpoints []endpoint.Endpoint[Req, Resp]
	err       error
}

// EndpointCacheOption configures an EndpointCache.
type EndpointCacheOption func(*endpointCacheConfig)

type endpointCacheConfig struct {
	invalidateOnError bool
	invalidateTimeout time.Duration
}

// InvalidateOnError configures EndpointCache to keep serving the last known
// good endpoints for timeout after a discovery error, then close all active
// endpoints and return the discovery error until a healthy update arrives.
func InvalidateOnError(timeout time.Duration) EndpointCacheOption {
	return func(cfg *endpointCacheConfig) {
		cfg.invalidateOnError = true
		cfg.invalidateTimeout = timeout
	}
}

// EndpointCache subscribes to an Instancer via Run(ctx) and maintains a
// lock-free atomic snapshot of typed Endpoints manufactured by a Factory.
type EndpointCache[Req, Resp any] struct {
	instancer Instancer
	factory   Factory[Req, Resp]
	logger    *slog.Logger
	cfg       endpointCacheConfig
	snap      atomic.Pointer[endpointSnapshot[Req, Resp]]
}

// NewEndpointCache constructs an EndpointCache. Call Run(ctx) to process
// discovery updates until ctx is canceled.
func NewEndpointCache[Req, Resp any](src Instancer, factory Factory[Req, Resp], logger *slog.Logger, opts ...EndpointCacheOption) *EndpointCache[Req, Resp] {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	var cfg endpointCacheConfig
	for _, opt := range opts {
		opt(&cfg)
	}
	c := &EndpointCache[Req, Resp]{
		instancer: src,
		factory:   factory,
		logger:    logger,
		cfg:       cfg,
	}
	c.snap.Store(&endpointSnapshot[Req, Resp]{})
	return c
}

// Endpoints returns the current active set of endpoints without acquiring locks.
func (c *EndpointCache[Req, Resp]) Endpoints() ([]endpoint.Endpoint[Req, Resp], error) {
	s := c.snap.Load()
	if s == nil {
		return nil, nil
	}
	if s.err != nil {
		return nil, s.err
	}
	return s.endpoints, nil
}

// Run consumes discovery events from the underlying Instancer until ctx is
// canceled, closing all active instance closers before returning ctx.Err().
func (c *EndpointCache[Req, Resp]) Run(ctx context.Context) error {
	active := make(map[string]endpointEntry[Req, Resp])
	events := make(chan Event, 1)

	watchCtx, cancelWatch := context.WithCancel(ctx)
	defer cancelWatch()

	doneWatch := make(chan struct{})
	go func() {
		defer close(doneWatch)
		for ev := range c.instancer.Watch(watchCtx) {
			select {
			case <-watchCtx.Done():
				return
			case events <- ev:
			}
		}
	}()

	var (
		errState   error
		graceTimer *time.Timer
		graceCh    <-chan time.Time
	)
	stopTimer := func() {
		if graceTimer != nil {
			graceTimer.Stop()
			graceTimer = nil
			graceCh = nil
		}
	}

	defer func() {
		stopTimer()
		cancelWatch()
		<-doneWatch
		c.snap.Store(&endpointSnapshot[Req, Resp]{err: ctx.Err()})
		closeAll(active)
	}()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()

		case ev := <-events:
			if ev.Err == nil {
				stopTimer()
				errState = nil
				eps := c.reconcile(ctx, active, ev.Instances)
				c.snap.Store(&endpointSnapshot[Req, Resp]{endpoints: eps})
				continue
			}

			c.logger.LogAttrs(ctx, slog.LevelWarn, "discovery error", slog.Any("err", ev.Err))
			if !c.cfg.invalidateOnError {
				continue
			}
			if errState != nil {
				continue
			}
			errState = ev.Err
			if c.cfg.invalidateTimeout <= 0 {
				c.snap.Store(&endpointSnapshot[Req, Resp]{err: errState})
				closeAll(active)
				clear(active)
				continue
			}
			graceTimer = time.NewTimer(c.cfg.invalidateTimeout)
			graceCh = graceTimer.C

		case <-graceCh:
			graceTimer = nil
			graceCh = nil
			if errState != nil {
				c.snap.Store(&endpointSnapshot[Req, Resp]{err: errState})
				closeAll(active)
				clear(active)
			}
		}
	}
}

func (c *EndpointCache[Req, Resp]) reconcile(ctx context.Context, active map[string]endpointEntry[Req, Resp], instances []string) []endpoint.Endpoint[Req, Resp] {
	sorted := make([]string, len(instances))
	copy(sorted, instances)
	slices.Sort(sorted)
	sorted = slices.Compact(sorted)

	next := make(map[string]endpointEntry[Req, Resp], len(sorted))
	for _, inst := range sorted {
		if entry, ok := active[inst]; ok {
			next[inst] = entry
			delete(active, inst)
			continue
		}
		ep, closer, err := c.factory(inst)
		if err != nil {
			c.logger.LogAttrs(ctx, slog.LevelError, "create instance endpoint", slog.String("instance", inst), slog.Any("err", err))
			continue
		}
		next[inst] = endpointEntry[Req, Resp]{ep: ep, closer: closer}
	}

	// Close stale instances that disappeared from discovery.
	closeAll(active)
	clear(active)
	maps.Copy(active, next)

	eps := make([]endpoint.Endpoint[Req, Resp], 0, len(sorted))
	for _, inst := range sorted {
		if entry, ok := active[inst]; ok {
			eps = append(eps, entry.ep)
		}
	}
	return eps
}

func closeAll[Req, Resp any](entries map[string]endpointEntry[Req, Resp]) {
	for _, entry := range entries {
		if entry.closer != nil {
			// Best-effort cleanup of removed instance resources.
			_ = entry.closer.Close()
		}
	}
}
