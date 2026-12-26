// Package statsd implements buffered StatsD and DogStatsD push metrics backends.
package statsd

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"time"

	"github.com/gamecrafters-io/go-kit/observability/internal/lv"
	"github.com/gamecrafters-io/go-kit/observability/internal/netconn"
	"github.com/gamecrafters-io/go-kit/observability/metrics"
)

// Statsd buffers plain StatsD metrics (without dimensional tags) and flushes
// aggregated lines on a caller-controlled schedule.
type Statsd struct {
	prefix   string
	logger   *slog.Logger
	rates    sync.Map
	counters *lv.Space
	gauges   *lv.Space
	timings  *lv.Space
}

// New constructs a buffered Statsd collector applying prefix to metric names.
func New(prefix string, logger *slog.Logger) *Statsd {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Statsd{
		prefix:   prefix,
		logger:   logger,
		counters: lv.NewSpace(),
		gauges:   lv.NewSpace(),
		timings:  lv.NewSpace(),
	}
}

// NewCounter returns a StatsD Counter with sampleRate in (0, 1].
func (s *Statsd) NewCounter(name string, sampleRate float64) *Counter {
	full := s.prefix + name
	s.rates.Store(full, sampleRate)
	return &Counter{name: full, space: s.counters, tagged: false}
}

// NewGauge returns a StatsD Gauge.
func (s *Statsd) NewGauge(name string) *Gauge {
	return &Gauge{name: s.prefix + name, space: s.gauges, tagged: false}
}

// NewTiming returns a StatsD millisecond timing Histogram.
func (s *Statsd) NewTiming(name string, sampleRate float64) *Timing {
	full := s.prefix + name
	s.rates.Store(full, sampleRate)
	return &Timing{name: full, space: s.timings, tagged: false}
}

// WriteTo flushes all buffered observations to w in StatsD wire format.
func (s *Statsd) WriteTo(w io.Writer) (int64, error) {
	return flushSpaces(w, s.counters, s.gauges, s.timings, &s.rates, false)
}

// WriteLoop flushes buffered metrics to w whenever tick fires until ctx is Done.
func (s *Statsd) WriteLoop(ctx context.Context, tick <-chan time.Time, w io.Writer) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick:
			if _, err := s.WriteTo(w); err != nil {
				s.logger.LogAttrs(ctx, slog.LevelWarn, "flush statsd metrics", slog.Any("err", err))
			}
		}
	}
}

// SendLoop manages a reconnecting network connection to address and flushes
// metrics every interval until ctx is canceled.
func (s *Statsd) SendLoop(ctx context.Context, interval time.Duration, network, address string) error {
	mgr := netconn.NewManager(network, address, s.logger)
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = mgr.Run(ctx)
	})
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	err := s.WriteLoop(ctx, ticker.C, mgr)
	wg.Wait()
	return err
}

// Counter is a StatsD or DogStatsD counter.
type Counter struct {
	name   string
	lvs    lv.LabelValues
	space  *lv.Space
	tagged bool
}

// With attaches dimensional tags when backed by DogStatsD; it is a no-op for plain StatsD.
func (c *Counter) With(labelValues ...string) metrics.Counter {
	if !c.tagged {
		return c
	}
	return &Counter{name: c.name, lvs: c.lvs.With(labelValues...), space: c.space, tagged: true}
}

// Add records delta for the counter.
func (c *Counter) Add(delta float64) {
	c.space.Observe(c.name, c.lvs, delta)
}

// Gauge is a StatsD or DogStatsD gauge.
type Gauge struct {
	name   string
	lvs    lv.LabelValues
	space  *lv.Space
	tagged bool
}

// With attaches dimensional tags when backed by DogStatsD; it is a no-op for plain StatsD.
func (g *Gauge) With(labelValues ...string) metrics.Gauge {
	if !g.tagged {
		return g
	}
	return &Gauge{name: g.name, lvs: g.lvs.With(labelValues...), space: g.space, tagged: true}
}

// Set sets the gauge value.
func (g *Gauge) Set(value float64) {
	g.space.Observe(g.name, g.lvs, value)
}

// Add adjusts the gauge value by delta.
func (g *Gauge) Add(delta float64) {
	g.space.Add(g.name, g.lvs, delta)
}

// Timing is a StatsD or DogStatsD timing histogram measured in milliseconds.
type Timing struct {
	name   string
	lvs    lv.LabelValues
	space  *lv.Space
	tagged bool
}

// With attaches dimensional tags when backed by DogStatsD; it is a no-op for plain StatsD.
func (t *Timing) With(labelValues ...string) metrics.Histogram {
	if !t.tagged {
		return t
	}
	return &Timing{name: t.name, lvs: t.lvs.With(labelValues...), space: t.space, tagged: true}
}

// Observe records a millisecond observation.
func (t *Timing) Observe(value float64) {
	t.space.Observe(t.name, t.lvs, value)
}

func flushSpaces(w io.Writer, counters, gauges, timings *lv.Space, rates *sync.Map, withTags bool) (int64, error) {
	var total int64

	for key, vals := range counters.Reset().All() {
		n, err := fmt.Fprintf(w, "%s:%g|c%s%s\n", key.Name, sumFloat(vals), sampleSuffix(rates, key.Name), dogTags(key.Labels, withTags))
		total += int64(n)
		if err != nil {
			return total, err
		}
	}

	for key, vals := range gauges.Reset().All() {
		n, err := fmt.Fprintf(w, "%s:%g|g%s\n", key.Name, vals[len(vals)-1], dogTags(key.Labels, withTags))
		total += int64(n)
		if err != nil {
			return total, err
		}
	}

	for key, vals := range timings.Reset().All() {
		rateStr := sampleSuffix(rates, key.Name)
		tagStr := dogTags(key.Labels, withTags)
		for _, v := range vals {
			n, err := fmt.Fprintf(w, "%s:%g|ms%s%s\n", key.Name, v, rateStr, tagStr)
			total += int64(n)
			if err != nil {
				return total, err
			}
		}
	}
	return total, nil
}

func sumFloat(vals []float64) float64 {
	var s float64
	for _, v := range vals {
		s += v
	}
	return s
}

func sampleSuffix(rates *sync.Map, name string) string {
	v, ok := rates.Load(name)
	if !ok {
		return ""
	}
	if r, ok := v.(float64); ok && r > 0 && r < 1.0 {
		return fmt.Sprintf("|@%g", r)
	}
	return ""
}
