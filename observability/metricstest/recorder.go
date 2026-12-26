// Package metricstest provides in-memory metrics test doubles for unit tests.
package metricstest

import (
	"slices"
	"strings"
	"sync"

	"github.com/gamecrafters-io/go-kit/observability/internal/lv"
	"github.com/gamecrafters-io/go-kit/observability/metrics"
)

type store struct {
	mu     sync.RWMutex
	series map[string][]float64
}

func newStore() *store {
	return &store{series: make(map[string][]float64)}
}

func labelKey(lvs lv.LabelValues) string {
	return strings.Join(lvs, "\x00")
}

// Counter is an in-memory metrics.Counter for unit tests.
type Counter struct {
	name string
	lvs  lv.LabelValues
	st   *store
}

// NewCounter constructs an in-memory Counter named name.
func NewCounter(name string) *Counter {
	return &Counter{name: name, st: newStore()}
}

// With returns a Counter scoped to additional labelValues.
func (c *Counter) With(labelValues ...string) metrics.Counter {
	return &Counter{name: c.name, lvs: c.lvs.With(labelValues...), st: c.st}
}

// Add increments the counter by delta.
func (c *Counter) Add(delta float64) {
	k := labelKey(c.lvs)
	c.st.mu.Lock()
	defer c.st.mu.Unlock()
	prev := 0.0
	if s := c.st.series[k]; len(s) > 0 {
		prev = s[0]
	}
	c.st.series[k] = []float64{prev + delta}
}

// Value returns the accumulated count for labelValues.
func (c *Counter) Value(labelValues ...string) float64 {
	k := labelKey(c.lvs.With(labelValues...))
	c.st.mu.RLock()
	defer c.st.mu.RUnlock()
	if s := c.st.series[k]; len(s) > 0 {
		return s[0]
	}
	return 0
}

// Gauge is an in-memory metrics.Gauge for unit tests.
type Gauge struct {
	name string
	lvs  lv.LabelValues
	st   *store
}

// NewGauge constructs an in-memory Gauge named name.
func NewGauge(name string) *Gauge {
	return &Gauge{name: name, st: newStore()}
}

// With returns a Gauge scoped to additional labelValues.
func (g *Gauge) With(labelValues ...string) metrics.Gauge {
	return &Gauge{name: g.name, lvs: g.lvs.With(labelValues...), st: g.st}
}

// Set overwrites the current gauge value.
func (g *Gauge) Set(value float64) {
	k := labelKey(g.lvs)
	g.st.mu.Lock()
	defer g.st.mu.Unlock()
	g.st.series[k] = []float64{value}
}

// Add adjusts the current gauge value by delta.
func (g *Gauge) Add(delta float64) {
	k := labelKey(g.lvs)
	g.st.mu.Lock()
	defer g.st.mu.Unlock()
	prev := 0.0
	if s := g.st.series[k]; len(s) > 0 {
		prev = s[0]
	}
	g.st.series[k] = []float64{prev + delta}
}

// Value returns the current gauge value for labelValues.
func (g *Gauge) Value(labelValues ...string) float64 {
	k := labelKey(g.lvs.With(labelValues...))
	g.st.mu.RLock()
	defer g.st.mu.RUnlock()
	if s := g.st.series[k]; len(s) > 0 {
		return s[0]
	}
	return 0
}

// Histogram is an in-memory metrics.Histogram recording raw observations.
type Histogram struct {
	name string
	lvs  lv.LabelValues
	st   *store
}

// NewHistogram constructs an in-memory Histogram named name.
func NewHistogram(name string) *Histogram {
	return &Histogram{name: name, st: newStore()}
}

// With returns a Histogram scoped to additional labelValues.
func (h *Histogram) With(labelValues ...string) metrics.Histogram {
	return &Histogram{name: h.name, lvs: h.lvs.With(labelValues...), st: h.st}
}

// Observe appends value to the recorded observations.
func (h *Histogram) Observe(value float64) {
	k := labelKey(h.lvs)
	h.st.mu.Lock()
	defer h.st.mu.Unlock()
	h.st.series[k] = append(h.st.series[k], value)
}

// Values returns a copy of all recorded observations for labelValues.
func (h *Histogram) Values(labelValues ...string) []float64 {
	k := labelKey(h.lvs.With(labelValues...))
	h.st.mu.RLock()
	defer h.st.mu.RUnlock()
	return slices.Clone(h.st.series[k])
}
