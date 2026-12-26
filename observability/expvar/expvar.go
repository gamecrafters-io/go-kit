// Package expvar implements Counter and Gauge backed by standard expvar variables.
package expvar

import (
	stdexpvar "expvar"

	"github.com/gamecrafters-io/go-kit/observability/metrics"
)

// Counter implements metrics.Counter over an expvar.Float.
type Counter struct {
	v *stdexpvar.Float
}

// NewCounter constructs an isolated Counter not registered in the global expvar map.
func NewCounter() *Counter {
	return &Counter{v: new(stdexpvar.Float)}
}

// PublishCounter constructs a Counter and publishes it under name in the global
// expvar registry. Only package main should typically call PublishCounter.
func PublishCounter(name string) *Counter {
	return &Counter{v: stdexpvar.NewFloat(name)}
}

// With is a no-op because expvar variables do not support dimensional labels.
func (c *Counter) With(...string) metrics.Counter { return c }

// Add increments the underlying expvar.Float by delta.
func (c *Counter) Add(delta float64) { c.v.Add(delta) }

// Float returns the current float64 value.
func (c *Counter) Float() float64 { return c.v.Value() }

// Gauge implements metrics.Gauge over an expvar.Float.
type Gauge struct {
	v *stdexpvar.Float
}

// NewGauge constructs an isolated Gauge not registered in the global expvar map.
func NewGauge() *Gauge {
	return &Gauge{v: new(stdexpvar.Float)}
}

// PublishGauge constructs a Gauge and publishes it under name in the global
// expvar registry.
func PublishGauge(name string) *Gauge {
	return &Gauge{v: stdexpvar.NewFloat(name)}
}

// With is a no-op because expvar variables do not support dimensional labels.
func (g *Gauge) With(...string) metrics.Gauge { return g }

// Set sets the underlying expvar.Float to value.
func (g *Gauge) Set(value float64) { g.v.Set(value) }

// Add adjusts the underlying expvar.Float by delta.
func (g *Gauge) Add(delta float64) { g.v.Add(delta) }

// Float returns the current float64 value.
func (g *Gauge) Float() float64 { return g.v.Value() }
