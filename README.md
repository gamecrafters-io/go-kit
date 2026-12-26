# go-kit

`go-kit` is a strongly typed, non-intrusive microservice toolkit built on
Go 1.27. It provides composable primitives for RPC endpoints, multi-protocol
transports, service discovery, resilience, observability, and security, while
keeping the root module free of third-party dependencies.

## Domains

-   `endpoint`: Generic `Endpoint[Req, Resp]` and onion `Middleware` chaining.
-   `transport`: Protocol bindings for HTTP, JSON-RPC 2.0, gRPC, AMQP, NATS,
    and serverless handlers.
-   `discovery`: Lock-free endpoint caching, load balancing, DNS SRV, Etcd v3,
    and Consul integrations.
-   `resilience`: Backoff, rate limiting, retries, timeouts, and circuit
    breaking.
-   `observability`: Structured `log/slog` helpers, metrics, StatsD, `expvar`,
    Prometheus, and OpenTelemetry instrumentation.
-   `security`: Constant-time HTTP Basic auth, JWT v5, and Casbin authorization.

## Quick test

```sh
go test ./...
```
