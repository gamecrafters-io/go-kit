# discovery

Package `discovery` provides reactive service instance watching via `iter.Seq`,
lock-free `atomic.Pointer` endpoint caching with explicit `Run(ctx)` lifetimes,
and service registration contracts.

## Usage

```go
cache := discovery.NewEndpointCache(instancer, factory, logger)
go func() { _ = cache.Run(ctx) }()
endpoints, err := cache.Endpoints()
```
