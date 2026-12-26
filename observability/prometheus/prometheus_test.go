package prometheus_test

import (
	"testing"

	stdprom "github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	kitprom "github.com/gamecrafters-io/go-kit/observability/prometheus"
)

func TestIsolatedRegistryCollectors(t *testing.T) {
	reg := stdprom.NewRegistry()

	reqs := kitprom.MustRegisterCounter(reg, stdprom.CounterOpts{
		Name: "rpc_requests_total",
		Help: "Total RPC requests.",
	}, []string{"method"})
	inflight := kitprom.MustRegisterGauge(reg, stdprom.GaugeOpts{
		Name: "rpc_inflight",
		Help: "In-flight RPC requests.",
	}, []string{"method"})
	latency := kitprom.MustRegisterHistogram(reg, stdprom.HistogramOpts{
		Name:    "rpc_latency_seconds",
		Help:    "RPC latency distribution.",
		Buckets: []float64{0.01, 0.1, 1.0},
	}, []string{"method"})

	reqs.With("method", "Create").Add(3)
	inflight.With("method", "Create").Set(5)
	inflight.With("method", "Create").Add(-2)
	latency.With("method", "Create").Observe(0.05)

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("reg.Gather() unexpected error: %v", err)
	}
	if len(families) != 3 {
		t.Fatalf("len(reg.Gather()) = %d, want 3", len(families))
	}

	count, err := testutil.GatherAndCount(reg, "rpc_requests_total")
	if err != nil || count != 1 {
		t.Errorf("GatherAndCount(rpc_requests_total) = (%d, %v), want (1, nil)", count, err)
	}
}
