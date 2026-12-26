package metrics

import "time"

// Timer measures elapsed duration and records it to a Histogram.
type Timer struct {
	h     Histogram
	start time.Time
	unit  time.Duration
}

// NewTimer starts a Timer reporting elapsed seconds to h.
func NewTimer(h Histogram) *Timer {
	return &Timer{
		h:     h,
		start: time.Now(),
		unit:  time.Second,
	}
}

// Unit sets the time unit divisor used by ObserveDuration (for example
// time.Millisecond).
func (t *Timer) Unit(u time.Duration) {
	if u > 0 {
		t.unit = u
	}
}

// ObserveDuration records the elapsed time since NewTimer in the configured unit.
func (t *Timer) ObserveDuration() {
	d := float64(time.Since(t.start)) / float64(t.unit)
	if d < 0 {
		d = 0
	}
	t.h.Observe(d)
}
