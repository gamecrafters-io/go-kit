# http

Package `http` binds typed `endpoint.Endpoint[Req, Resp]` handlers and clients
to standard `net/http` servers and clients, using `encoding/json/v2` for
streaming JSON serialization and Google JSON Style Guide envelopes.

## Usage

```go
srv := kithttp.NewServer(
	ep,
	kithttp.DecodeJSON[CreateRequest](json.RejectUnknownMembers(true)),
	kithttp.EncodeJSON[CreateResponse](),
)
http.Handle("POST /v1/items", srv)
```
