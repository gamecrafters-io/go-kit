# ratelimit

Package `ratelimit` provides typed `endpoint.Middleware` rate limiters
(`NewErroring` and `NewDelaying`) and a lock-free CAS `TokenBucket` compatible
with `Allower` and `Waiter`.

## Usage

```go
bucket := ratelimit.NewTokenBucket(100, 20)
mw := ratelimit.NewErroring[Req, Resp](bucket)
```
