// Package prometheus implements observability/metrics interfaces backed by
// Prometheus vector collectors.
package prometheus

import (
	stdprom "github.com/prometheus/client_golang/prometheus"

	"github.com/gamecrafters-io/go-kit/observability/internal/lv"
	"github.com/gamecrafters-io/go-kit/observability/metrics"
)

// Counter implements metrics.Counter over a *prometheus.CounterVec.
type Counter struct {
	cv  *stdprom.CounterVec
	lvs lv.LabelValues
}

// NewCounter wraps an existing *prometheus.CounterVec.
func NewCounter(cv *stdprom.CounterVec) *Counter {
	return &Counter{cv: cv}
}

// RegisterCounter constructs a CounterVec, registers it with reg, and returns a Counter.
func RegisterCounter(reg stdprom.Registerer, opts stdprom.CounterOpts, labelNames []string) (*Counter, error) {
	cv := stdprom.NewCounterVec(opts, labelNames)
	if err := reg.Register(cv); err != nil {
		return nil, err
	}
	return NewCounter(cv), nil
}

// MustRegisterCounter constructs a CounterVec and registers it with reg,
// panicking if registration fails (intended for startup initialization).
func MustRegisterCounter(reg stdprom.Registerer, opts stdprom.CounterOpts, labelNames []string) *Counter {
	cv := stdprom.NewCounterVec(opts, labelNames)
	reg.MustRegister(cv)
	return NewCounter(cv)
}

// With returns a Counter scoped to additional key/value label pairs.
func (c *Counter) With(labelValues ...string) metrics.Counter {
	return &Counter{cv: c.cv, lvs: c.lvs.With(labelValues...)}
}

// Add increments the Prometheus counter by delta.
func (c *Counter) Add(delta float64) {
	c.cv.With(makeLabels(c.lvs)).Add(delta)
}

// Gauge implements metrics.Gauge over a *prometheus.GaugeVec.
type Gauge struct {
	gv  *stdprom.GaugeVec
	lvs lv.LabelValues
}

// NewGauge wraps an existing *prometheus.GaugeVec.
func NewGauge(gv *stdprom.GaugeVec) *Gauge {
	return &Gauge{gv: gv}
}

// RegisterGauge constructs a GaugeVec, registers it with reg, and returns a Gauge.
func RegisterGauge(reg stdprom.Registerer, opts stdprom.GaugeOpts, labelNames []string) (*Gauge, error) {
	gv := stdprom.NewGaugeVec(opts, labelNames)
	if err := reg.Register(gv); err != nil {
		return nil, err
	}
	return NewGauge(gv), nil
}

// MustRegisterGauge constructs a GaugeVec and registers it with reg, panicking
// on failure.
func MustRegisterGauge(reg stdprom.Registerer, opts stdprom.GaugeOpts, labelNames []string) *Gauge {
	gv := stdprom.NewGaugeVec(opts, labelNames)
	reg.MustRegister(gv)
	return NewGauge(gv)
}

// With returns a Gauge scoped to additional key/value label pairs.
func (g *Gauge) With(labelValues ...string) metrics.Gauge {
	return &Gauge{gv: g.gv, lvs: g.lvs.With(labelValues...)}
}

// Set sets the Prometheus gauge to value.
func (g *Gauge) Set(value float64) {
	g.gv.With(makeLabels(g.lvs)).Set(value)
}

// Add adjusts the Prometheus gauge by delta.
func (g *Gauge) Add(delta float64) {
	g.gv.With(makeLabels(g.lvs)).Add(delta)
}

// Histogram implements metrics.Histogram over a *prometheus.HistogramVec.
type Histogram struct {
	hv  *stdprom.HistogramVec
	lvs lv.LabelValues
}

// NewHistogram wraps an existing *prometheus.HistogramVec.
func NewHistogram(hv *stdprom.HistogramVec) *Histogram {
	return &Histogram{hv: hv}
}

// RegisterHistogram constructs a HistogramVec, registers it with reg, and returns a Histogram.
func RegisterHistogram(reg stdprom.Registerer, opts stdprom.HistogramOpts, labelNames []string) (*Histogram, error) {
	hv := stdprom.NewHistogramVec(opts, labelNames)
	if err := reg.Register(hv); err != nil {
		return nil, err
	}
	return NewHistogram(hv), nil
}

// MustRegisterHistogram constructs a HistogramVec and registers it with reg,
// panicking on failure.
func MustRegisterHistogram(reg stdprom.Registerer, opts stdprom.HistogramOpts, labelNames []string) *Histogram {
	hv := stdprom.NewHistogramVec(opts, labelNames)
	reg.MustRegister(hv)
	return NewHistogram(hv)
}

// With returns a Histogram scoped to additional key/value label pairs.
func (h *Histogram) With(labelValues ...string) metrics.Histogram {
	return &Histogram{hv: h.hv, lvs: h.lvs.With(labelValues...)}
}

// Observe records value in the Prometheus histogram.
func (h *Histogram) Observe(value float64) {
	h.hv.With(makeLabels(h.lvs)).Observe(value)
}

// Summary implements metrics.Histogram over a *prometheus.SummaryVec.
type Summary struct {
	sv  *stdprom.SummaryVec
	lvs lv.LabelValues
}

// NewSummary wraps an existing *prometheus.SummaryVec.
func NewSummary(sv *stdprom.SummaryVec) *Summary {
	return &Summary{sv: sv}
}

// RegisterSummary constructs a SummaryVec, registers it with reg, and returns a Summary.
func RegisterSummary(reg stdprom.Registerer, opts stdprom.SummaryOpts, labelNames []string) (*Summary, error) {
	sv := stdprom.NewSummaryVec(opts, labelNames)
	if err := reg.Register(sv); err != nil {
		return nil, err
	}
	return NewSummary(sv), nil
}

// MustRegisterSummary constructs a SummaryVec and registers it with reg,
// panicking on failure.
func MustRegisterSummary(reg stdprom.Registerer, opts stdprom.SummaryOpts, labelNames []string) *Summary {
	sv := stdprom.NewSummaryVec(opts, labelNames)
	reg.MustRegister(sv)
	return NewSummary(sv)
}

// With returns a Summary scoped to additional key/value label pairs.
func (s *Summary) With(labelValues ...string) metrics.Histogram {
	return &Summary{sv: s.sv, lvs: s.lvs.With(labelValues...)}
}

// Observe records value in the Prometheus summary.
func (s *Summary) Observe(value float64) {
	s.sv.With(makeLabels(s.lvs)).Observe(value)
}

func makeLabels(lvs lv.LabelValues) stdprom.Labels {
	labels := make(stdprom.Labels, len(lvs)/2)
	for i := 0; i < len(lvs); i += 2 {
		val := lv.MissingValue
		if i+1 < len(lvs) {
			val = lvs[i+1]
		}
		labels[lvs[i]] = val
	}
	return labels
}
