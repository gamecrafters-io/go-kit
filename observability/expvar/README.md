# expvar

Package `expvar` implements `metrics.Counter` and `metrics.Gauge` backed by
standard library `expvar.Float` values without forcing global state registration
unless explicitly published.

## Usage

```go
counter := kitexpvar.NewCounter()
```
