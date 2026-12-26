# casbin

Package `casbin` provides a typed `endpoint.Middleware[Req, Resp]` that enforces
RBAC/ABAC policies against a pre-initialized `casbin/v2` enforcer (such as
`*casbin.SyncedEnforcer`) without per-request disk reloads.

## Usage

```go
mw := casbin.NewEnforcer(enforcer, func(ctx context.Context, req OrderReq) (string, string, string, error) {
	return userFrom(ctx), "/orders", "write", nil
})
```
