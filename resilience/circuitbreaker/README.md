# circuitbreaker

Package `circuitbreaker` provides a typed `endpoint.Middleware[Req, Resp]`
backed by `sony/gobreaker/v2` generic `CircuitBreaker[Resp]` state machines.

## Usage

```go
cb := gobreaker.NewCircuitBreaker[OrderResp](gobreaker.Settings{Name: "orders"})
mw := circuitbreaker.NewGobreaker[OrderReq, OrderResp](cb)
```
