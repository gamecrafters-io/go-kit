# metricstest

Package `metricstest` provides in-memory `Counter`, `Gauge`, and `Histogram`
recorders for unit testing instrumented services without global registries.

## Usage

```go
reqCount := metricstest.NewCounter("requests_total")
svc := NewInstrumentedService(svc, reqCount)
// Assert reqCount.Value("method", "Create") == 1
```
