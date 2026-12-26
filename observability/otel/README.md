# otel

Package `otel` provides unified OpenTelemetry distributed tracing, RPC metrics
instrumentation, W3C `traceparent` HTTP propagation hooks, and a `TraceHandler`
that injects `trace_id` and `span_id` into `log/slog` records.

## Usage

```go
ep := endpoint.Use(baseEndpoint, otel.Instrument[Req, Resp]("order.Create"))
logger := slog.New(otel.NewTraceHandler(slog.NewJSONHandler(os.Stdout, nil)))
```
