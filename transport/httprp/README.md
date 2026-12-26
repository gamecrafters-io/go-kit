# httprp

Package `httprp` provides a single-host HTTP reverse proxy `http.Handler` with
composable pre-proxy `RequestFunc` hooks and diagnostic error handling.

## Usage

```go
proxy := httprp.NewServer(targetURL, httprp.ServerBefore(injectHeader))
```
