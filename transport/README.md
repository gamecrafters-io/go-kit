# transport

Package `transport` defines shared contracts used across protocol bindings,
including diagnostic error handling backed by `log/slog`.

## Usage

```go
handler := transport.NewSlogErrorHandler(slog.Default())
handler.Handle(ctx, err)
```
