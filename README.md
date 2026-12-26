<a id="readme-top"></a>

<div align="center">
  <h1>go-kit</h1>

  <p>
    A strongly typed, non-intrusive microservice toolkit for Go 1.27, with a
    zero-dependency core and nested protocol, discovery, resilience,
    observability, and security modules.
  </p>

[![Contributors][contributors-shield]][contributors-url]
[![Forks][forks-shield]][forks-url]
[![Stars][stars-shield]][stars-url]
[![Issues][issues-shield]][issues-url]
[![License][license-shield]][license-url]

  <p>
    <a href="https://pkg.go.dev/github.com/gamecrafters-io/go-kit">Documentation</a>
    &middot;
    <a href="#usage">Usage</a>
    &middot;
    <a href="https://github.com/gamecrafters-io/go-kit/issues/new?labels=bug">Report a bug</a>
    &middot;
    <a href="https://github.com/gamecrafters-io/go-kit/issues/new?labels=enhancement">Suggest a feature</a>
  </p>
</div>

<details>
  <summary>Table of Contents</summary>
  <ol>
    <li>
      <a href="#about-the-project">About The Project</a>
      <ul>
        <li><a href="#built-with">Built With</a></li>
      </ul>
    </li>
    <li>
      <a href="#getting-started">Getting Started</a>
      <ul>
        <li><a href="#prerequisites">Prerequisites</a></li>
        <li><a href="#installation">Installation</a></li>
      </ul>
    </li>
    <li>
      <a href="#usage">Usage</a>
      <ul>
        <li><a href="#endpoints-and-middlewares">Endpoints and Middlewares</a></li>
        <li><a href="#http-and-json-rpc-transports">HTTP and JSON-RPC Transports</a></li>
        <li><a href="#grpc-and-messaging-transports">gRPC and Messaging Transports</a></li>
        <li><a href="#service-discovery-and-resilience">Service Discovery and Resilience</a></li>
        <li><a href="#observability-and-security">Observability and Security</a></li>
      </ul>
    </li>
    <li><a href="#roadmap">Roadmap</a></li>
    <li><a href="#contributing">Contributing</a></li>
    <li><a href="#contributors">Contributors</a></li>
    <li><a href="#contact">Contact</a></li>
    <li><a href="#license">License</a></li>
  </ol>
</details>

## About The Project

`go-kit` provides explicit, composable building blocks for distributed Go
services without imposing a framework, global state, or runtime reflection.
Every RPC action is modeled as a generic `endpoint.Endpoint[Req, Resp]` wrapped
in onion middlewares and bound to one or more network transports, so domain
logic stays decoupled from wire formats and infrastructure SDKs.

Key features:

- Compile-time type safety end to end via generic `Endpoint[Req, Resp]` and
  `Middleware[Req, Resp]`, with zero interface-boxing allocations on the call
  path.
- Zero external dependencies in the root module; third-party integrations live
  in independent in-place nested Go modules (`transport/grpc`,
  `transport/amqp`, `transport/nats`, `discovery/etcdv3`, `discovery/consul`,
  `resilience/circuitbreaker`, `observability/otel`,
  `observability/prometheus`, `security/jwt`, and `security/casbin`).
- Streaming JSON serialization built on Go 1.27 `encoding/json/v2`, Google JSON
  Style Guide `Envelope[T]` and `ErrorBody` payloads, `http.ResponseController`
  unwrapping, and heterogeneous JSON-RPC 2.0 routing via Go 1.27 generic
  methods.
- Lock-free `atomic.Pointer` endpoint caching and `iter.Seq` discovery streams
  with explicit `Run(ctx)` goroutine lifetimes.
- Native `log/slog` context propagation and unified OpenTelemetry tracing,
  W3C `traceparent` propagation, and RPC metric instrumentation.

### Built With

- [Go 1.27](https://go.dev/)
- [gRPC](https://grpc.io/) & [Protocol Buffers](https://protobuf.dev/)
- [OpenTelemetry](https://opentelemetry.io/) & [Prometheus](https://prometheus.io/)
- [Etcd v3](https://etcd.io/) & [HashiCorp Consul](https://www.consul.io/)
- [RabbitMQ AMQP 0-9-1](https://github.com/rabbitmq/amqp091-go) & [NATS](https://nats.io/)
- [Sony Gobreaker v2](https://github.com/sony/gobreaker), [golang-jwt v5](https://github.com/golang-jwt/jwt), & [Casbin v2](https://casbin.org/)

[Back to top](#readme-top)

## Getting Started

### Prerequisites

- Go: 1.27 or later

### Installation

1. Add the zero-dependency core module to your Go project.

   ```sh
   go get github.com/gamecrafters-io/go-kit
   ```

2. Install only the optional nested submodules your service uses.

   ```sh
   go get github.com/gamecrafters-io/go-kit/observability/otel
   go get github.com/gamecrafters-io/go-kit/transport/grpc
   go get github.com/gamecrafters-io/go-kit/security/jwt
   go get github.com/gamecrafters-io/go-kit/resilience/circuitbreaker
   ```

3. To develop or run checks across the full multi-module workspace locally,
   clone the repository and run the test suite.

   ```sh
   git clone https://github.com/gamecrafters-io/go-kit.git
   cd go-kit
   go test ./...
   ```

[Back to top](#readme-top)

## Usage

### Endpoints and Middlewares

Wrap a domain function in an `endpoint.Endpoint[Req, Resp]` and compose
cross-cutting middlewares from outer to inner with `endpoint.Use`:

```go
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/gamecrafters-io/go-kit/endpoint"
	"github.com/gamecrafters-io/go-kit/observability/logging"
	"github.com/gamecrafters-io/go-kit/resilience/ratelimit"
	"github.com/gamecrafters-io/go-kit/resilience/timeout"
)

type CreateOrderRequest struct {
	SKU      string `json:"sku"`
	Quantity int    `json:"quantity"`
}

type CreateOrderResponse struct {
	OrderID string `json:"orderId"`
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	limiter := ratelimit.NewTokenBucket(100, 20)

	createEP := endpoint.Use(
		func(_ context.Context, req CreateOrderRequest) (CreateOrderResponse, error) {
			return CreateOrderResponse{OrderID: "ord-101"}, nil
		},
		logging.Middleware[CreateOrderRequest, CreateOrderResponse](logger, "order.Create", slog.LevelInfo),
		ratelimit.NewErroring[CreateOrderRequest, CreateOrderResponse](limiter),
		timeout.Middleware[CreateOrderRequest, CreateOrderResponse](2*time.Second, nil),
	)
	_ = createEP
}
```

### HTTP and JSON-RPC Transports

Expose the same typed `Endpoint` simultaneously over REST/HTTP (with
`encoding/json/v2` validation) and JSON-RPC 2.0 (using Go 1.27 generic method
registration without `any`):

```go
mux := http.NewServeMux()
mux.Handle("POST /v1/orders", kithttp.NewServer(
	createEP,
	kithttp.DecodeJSON[CreateOrderRequest](json.RejectUnknownMembers(true)),
	kithttp.EncodeEnvelopedJSON[CreateOrderResponse]("1.0"),
	kithttp.ServerBefore[CreateOrderRequest, CreateOrderResponse](kithttp.PopulateRequestContext),
))

rpcServer := jsonrpc.NewServer(jsonrpc.ServerJSONOptions(json.RejectUnknownMembers(true)))
rpcServer.Register("order.create", createEP)
mux.Handle("POST /rpc", rpcServer)
```

### gRPC and Messaging Transports

- **`transport/grpc`**: Binds typed endpoints to gRPC unary servers and clients
  using compile-time `PtrMessage` constraints and zero runtime reflection.
- **`transport/amqp`** and **`transport/nats`**: Bind typed endpoints to
  RabbitMQ and NATS request-reply or one-way consumers with header-based
  deadline and trace propagation.
- **`transport/lambda`**: Adapts typed endpoints to the byte-oriented
  `Invoke(ctx, payload)` serverless handler contract in the zero-dependency
  core module.

### Service Discovery and Resilience

Combine `discovery.EndpointCache` (`atomic.Pointer` reads), `lb.NewRoundRobin`,
and `retry.Balance` for client-side failover with jittered backoff:

```go
cache := discovery.NewEndpointCache(instancer, factory, logger, discovery.InvalidateOnError(30*time.Second))
go func() { _ = cache.Run(ctx) }()

balancer := lb.NewRoundRobin(cache)
clientEP := retry.Balance(balancer, retry.Policy{
	MaxAttempts: 3,
	Timeout:     2 * time.Second,
	Backoff:     backoff.NewFullJitter(50*time.Millisecond, 500*time.Millisecond),
})
```

### Observability and Security

- **`observability/otel`**: Provides `otel.Instrument`, `HTTPServerOptions`,
  `HTTPClientOptions`, and `NewTraceHandler` to correlate spans, metrics, and
  `log/slog` records via `trace_id` and `span_id`.
- **`observability/metrics`**, **`statsd`**, **`expvar`**, and
  **`prometheus`**: Pluggable `Counter`, `Gauge`, and `Histogram` abstractions
  with in-memory `metricstest` recorders for unit tests.
- **`security/basic`**, **`security/jwt`**, and **`security/casbin`**:
  Constant-time HTTP Basic auth, algorithm-allowlisted JWT v5 signing and
  verification, and pre-loaded `SyncedEnforcer` RBAC/ABAC authorization.

Read the [package documentation][docs-url] for complete API details and
runnable examples.

[Back to top](#readme-top)

## Roadmap

- [ ] gRPC server-streaming and bidirectional-streaming endpoint adapters
- [ ] NATS JetStream durable consumer transport submodule
- [ ] Kubernetes EndpointSlice service discovery submodule
- [ ] OpenAPI 3.1 schema generation for typed HTTP endpoints

Track planned work and known problems in the [issue tracker][issues-url].

[Back to top](#readme-top)

## Contributing

Use issues to discuss bugs and proposals. To submit a code change:

1. Fork the repository.
2. Create a branch: `git checkout -b feature/feature-name`.
3. Make your changes and run `gofmt -s -l .`, `go fix -diff ./...`,
   `go vet ./...`, and `go test -race ./...` across affected modules.
4. Commit your changes: `git commit -m "feat: Describe the change"`.
5. Push your branch: `git push origin feature/feature-name`.
6. Open a pull request describing the change and how you verified it.

[Back to top](#readme-top)

## Contributors

Thanks to everyone who has helped improve this project.

<a href="https://github.com/gamecrafters-io/go-kit/graphs/contributors">
  <img src="https://contrib.rocks/image?repo=gamecrafters-io/go-kit" alt="contrib.rocks image" />
</a>

[Back to top](#readme-top)

## Contact

GameCrafters: [support@gamecrafters.io](mailto:support@gamecrafters.io)

[Back to top](#readme-top)

## License

This project is licensed under the MIT License.

[Back to top](#readme-top)

[docs-url]: https://pkg.go.dev/github.com/gamecrafters-io/go-kit
[contributors-shield]: https://img.shields.io/github/contributors/gamecrafters-io/go-kit.svg?style=for-the-badge
[contributors-url]: https://github.com/gamecrafters-io/go-kit/graphs/contributors
[forks-shield]: https://img.shields.io/github/forks/gamecrafters-io/go-kit.svg?style=for-the-badge
[forks-url]: https://github.com/gamecrafters-io/go-kit/network/members
[stars-shield]: https://img.shields.io/github/stars/gamecrafters-io/go-kit.svg?style=for-the-badge
[stars-url]: https://github.com/gamecrafters-io/go-kit/stargazers
[issues-shield]: https://img.shields.io/github/issues/gamecrafters-io/go-kit.svg?style=for-the-badge
[issues-url]: https://github.com/gamecrafters-io/go-kit/issues
[license-shield]: https://img.shields.io/badge/License-MIT-blue.svg?style=for-the-badge
[license-url]: #license
