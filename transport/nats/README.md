# nats

Package `nats` binds typed `endpoint.Endpoint[Req, Resp]` handlers and clients
to NATS (`nats-io/nats.go`) request-reply and one-way messaging with
`nats.Header` deadline and W3C trace propagation support.

## Usage

```go
sub := kitnats.NewSubscriber(ep, kitnats.DecodeJSON[Req](), kitnats.EncodeJSON[Resp]())
nc.Subscribe("orders.create", sub.Handler(ctx, nc))
```
