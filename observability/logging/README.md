# logging

Package `logging` provides `log/slog` context attribute propagation
(`ContextHandler`, `WithAttrs`) and typed `endpoint.Middleware` request duration
logging.

## Usage

```go
logger := slog.New(logging.NewContextHandler(slog.NewJSONHandler(os.Stdout, nil)))
mw := logging.Middleware[Req, Resp](logger, "order.Create", slog.LevelInfo)
```
