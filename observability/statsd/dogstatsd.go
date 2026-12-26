package statsd

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/gamecrafters-io/go-kit/observability/internal/lv"
	"github.com/gamecrafters-io/go-kit/observability/internal/netconn"
)

// Dogstatsd buffers Datadog-flavored StatsD metrics supporting arbitrary
// key:value dimensional tags via With(labelValues...).
type Dogstatsd struct {
	prefix   string
	logger   *slog.Logger
	rates    sync.Map
	counters *lv.Space
	gauges   *lv.Space
	timings  *lv.Space
}

// NewDogstatsd constructs a buffered Dogstatsd collector applying prefix to
// metric names.
func NewDogstatsd(prefix string, logger *slog.Logger) *Dogstatsd {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Dogstatsd{
		prefix:   prefix,
		logger:   logger,
		counters: lv.NewSpace(),
		gauges:   lv.NewSpace(),
		timings:  lv.NewSpace(),
	}
}

// NewCounter returns a tagged DogStatsD Counter.
func (d *Dogstatsd) NewCounter(name string, sampleRate float64) *Counter {
	full := d.prefix + name
	d.rates.Store(full, sampleRate)
	return &Counter{name: full, space: d.counters, tagged: true}
}

// NewGauge returns a tagged DogStatsD Gauge.
func (d *Dogstatsd) NewGauge(name string) *Gauge {
	return &Gauge{name: d.prefix + name, space: d.gauges, tagged: true}
}

// NewTiming returns a tagged DogStatsD millisecond timing Histogram.
func (d *Dogstatsd) NewTiming(name string, sampleRate float64) *Timing {
	full := d.prefix + name
	d.rates.Store(full, sampleRate)
	return &Timing{name: full, space: d.timings, tagged: true}
}

// WriteTo flushes buffered observations to w in DogStatsD tagged wire format.
func (d *Dogstatsd) WriteTo(w io.Writer) (int64, error) {
	return flushSpaces(w, d.counters, d.gauges, d.timings, &d.rates, true)
}

// WriteLoop flushes buffered metrics to w whenever tick fires until ctx is Done.
func (d *Dogstatsd) WriteLoop(ctx context.Context, tick <-chan time.Time, w io.Writer) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick:
			if _, err := d.WriteTo(w); err != nil {
				d.logger.LogAttrs(ctx, slog.LevelWarn, "flush dogstatsd metrics", slog.Any("err", err))
			}
		}
	}
}

// SendLoop manages a reconnecting network connection to address and flushes
// tagged metrics every interval until ctx is canceled.
func (d *Dogstatsd) SendLoop(ctx context.Context, interval time.Duration, network, address string) error {
	mgr := netconn.NewManager(network, address, d.logger)
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = mgr.Run(ctx)
	})
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	err := d.WriteLoop(ctx, ticker.C, mgr)
	wg.Wait()
	return err
}

func dogTags(lvs lv.LabelValues, enabled bool) string {
	if !enabled || len(lvs) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("|#")
	for i := 0; i < len(lvs); i += 2 {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(lvs[i])
		b.WriteByte(':')
		if i+1 < len(lvs) {
			b.WriteString(lvs[i+1])
		} else {
			b.WriteString(lv.MissingValue)
		}
	}
	return b.String()
}
