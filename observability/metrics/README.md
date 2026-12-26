# metrics

Package `metrics` defines the core `Counter`, `Gauge`, and `Histogram` telemetry
interfaces, along with `Timer`, `Multi` fan-out adapters, and no-op `Discard`
implementations.

## Usage

```go
timer := metrics.NewTimer(requestDuration.With("method", "Create"))
defer timer.ObserveDuration()
```
