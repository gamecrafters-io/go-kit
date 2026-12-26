# amqp

Package `amqp` binds typed `endpoint.Endpoint[Req, Resp]` handlers and clients
to AMQP 0-9-1 (`rabbitmq/amqp091-go`) request-reply and one-way delivery flows
with deadline propagation and configurable acknowledgment strategies.

## Usage

```go
sub := kitamqp.NewSubscriber(ep, kitamqp.DecodeJSON[Req](), kitamqp.EncodeJSON[Resp]())
go func() { _ = sub.Run(ctx, deliveries, ch) }()
```
