# endpoint

Package `endpoint` defines the core `Endpoint[Req, Resp]` function type,
composable `Middleware[Req, Resp]` decorators, and the `Failer` interface for
domain-level failures.

## Usage

```go
ep := endpoint.Use(baseEndpoint, loggingMiddleware, metricMiddleware)
resp, err := ep(ctx, req)
```
