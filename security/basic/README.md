# basic

Package `basic` implements HTTP Basic Authentication as a typed
`endpoint.Middleware`, comparing SHA-256 credential digests in constant time via
`crypto/subtle`.

## Usage

```go
mw := basic.Middleware[Req, Resp]("admin", secretPassword, "Restricted")
```
