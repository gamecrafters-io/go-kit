package metrics

type discardCounter struct{}

// NewDiscardCounter returns a no-op Counter.
func NewDiscardCounter() Counter { return discardCounter{} }

func (c discardCounter) With(...string) Counter { return c }
func (discardCounter) Add(float64)              {}

type discardGauge struct{}

// NewDiscardGauge returns a no-op Gauge.
func NewDiscardGauge() Gauge { return discardGauge{} }

func (g discardGauge) With(...string) Gauge { return g }
func (discardGauge) Set(float64)            {}
func (discardGauge) Add(float64)            {}

type discardHistogram struct{}

// NewDiscardHistogram returns a no-op Histogram.
func NewDiscardHistogram() Histogram { return discardHistogram{} }

func (h discardHistogram) With(...string) Histogram { return h }
func (discardHistogram) Observe(float64)            {}
