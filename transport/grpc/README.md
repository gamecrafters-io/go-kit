# grpc

Package `grpc` binds typed `endpoint.Endpoint[Req, Resp]` handlers and clients
to gRPC unary servers and clients with compile-time `proto.Message` validation
and zero runtime reflection.

## Usage

```go
client := kitgrpc.NewClient(conn, "order.v1.OrderService", "Create", encodeReq, decodeResp)
resp, err := client.Endpoint()(ctx, req)
```
