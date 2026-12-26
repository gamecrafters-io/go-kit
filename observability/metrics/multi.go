package metrics

type multiCounter []Counter

// NewMultiCounter fans Counter operations out to all provided counters.
func NewMultiCounter(counters ...Counter) Counter {
	cp := make(multiCounter, len(counters))
	copy(cp, counters)
	return cp
}

func (m multiCounter) With(labelValues ...string) Counter {
	next := make(multiCounter, len(m))
	for i, c := range m {
		next[i] = c.With(labelValues...)
	}
	return next
}

func (m multiCounter) Add(delta float64) {
	for _, c := range m {
		c.Add(delta)
	}
}

type multiGauge []Gauge

// NewMultiGauge fans Gauge operations out to all provided gauges.
func NewMultiGauge(gauges ...Gauge) Gauge {
	cp := make(multiGauge, len(gauges))
	copy(cp, gauges)
	return cp
}

func (m multiGauge) With(labelValues ...string) Gauge {
	next := make(multiGauge, len(m))
	for i, g := range m {
		next[i] = g.With(labelValues...)
	}
	return next
}

func (m multiGauge) Set(value float64) {
	for _, g := range m {
		g.Set(value)
	}
}

func (m multiGauge) Add(delta float64) {
	for _, g := range m {
		g.Add(delta)
	}
}

type multiHistogram []Histogram

// NewMultiHistogram fans Histogram observations out to all provided histograms.
func NewMultiHistogram(histograms ...Histogram) Histogram {
	cp := make(multiHistogram, len(histograms))
	copy(cp, histograms)
	return cp
}

func (m multiHistogram) With(labelValues ...string) Histogram {
	next := make(multiHistogram, len(m))
	for i, h := range m {
		next[i] = h.With(labelValues...)
	}
	return next
}

func (m multiHistogram) Observe(value float64) {
	for _, h := range m {
		h.Observe(value)
	}
}
