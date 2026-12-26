# prometheus

Package `prometheus` adapts `prometheus/client_golang` vector collectors to
`observability/metrics` interfaces (`Counter`, `Gauge`, `Histogram`, and
`Summary`) using explicit `prometheus.Registerer` injection.

## Usage

```go
reg := stdprom.NewRegistry()
reqs := prometheus.MustRegisterCounter(reg, stdprom.CounterOpts{
	Name: "orders_requests_total",
	Help: "Total order requests.",
}, []string{"method"})
reqs.With("method", "Create").Add(1)
```
