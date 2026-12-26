package expvar_test

import (
	"testing"

	kitexpvar "github.com/gamecrafters-io/go-kit/observability/expvar"
)

func TestIsolatedCounterAndGauge(t *testing.T) {
	c := kitexpvar.NewCounter()
	c.With("ignored", "label").Add(2.5)
	c.Add(1.5)
	if got := c.Float(); got != 4.0 {
		t.Errorf("Counter.Float() = %v, want 4.0", got)
	}

	g := kitexpvar.NewGauge()
	g.Set(10)
	g.Add(-3)
	if got := g.Float(); got != 7.0 {
		t.Errorf("Gauge.Float() = %v, want 7.0", got)
	}
}
