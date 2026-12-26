# lambda

Package `lambda` adapts typed `endpoint.Endpoint[Req, Resp]` functions to the
standard `Invoke(ctx context.Context, payload []byte) ([]byte, error)`
serverless handler signature without requiring cloud-vendor SDK dependencies.

## Usage

```go
h := lambda.NewHandler(ep, lambda.DecodeJSON[Req](), lambda.EncodeJSON[Resp]())
```
