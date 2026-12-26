// Package metrics defines pluggable Counter, Gauge, and Histogram interfaces.
package metrics

// Counter accumulates values monotonically, such as total requests served.
type Counter interface {
	With(labelValues ...string) Counter
	Add(delta float64)
}

// Gauge records point-in-time values that can move up or down, such as active
// connections or queue depth.
type Gauge interface {
	With(labelValues ...string) Gauge
	Set(value float64)
	Add(delta float64)
}

// Histogram records repeated observations of a distribution, such as request
// latencies or payload sizes.
type Histogram interface {
	With(labelValues ...string) Histogram
	Observe(value float64)
}
