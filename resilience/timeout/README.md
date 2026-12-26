# timeout

Package `timeout` provides a typed `endpoint.Middleware` that bounds endpoint
execution time using `context.WithTimeoutCause`.

## Usage

```go
mw := timeout.Middleware[Req, Resp](500*time.Millisecond, nil)
```
