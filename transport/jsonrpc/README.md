# jsonrpc

Package `jsonrpc` implements a strongly typed JSON-RPC 2.0 server and client
over HTTP. Using Go 1.27 generic methods, `*Server.Register[Req, Resp]` binds
heterogeneous typed endpoints without exposing `any` in user code.

## Usage

```go
srv := jsonrpc.NewServer()
srv.Register("math.add", addEndpoint)
```
