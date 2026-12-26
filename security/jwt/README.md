# jwt

Package `jwt` provides typed JWT v5 (`golang-jwt/jwt/v5`) signing and parsing
middlewares with mandatory algorithm allowlist enforcement and HTTP Bearer
header hooks.

## Usage

```go
mw := jwt.NewParser[Req, Resp](keyFunc, []string{"RS256"}, newClaims)
claims, ok := jwt.ClaimsFromContext[*MyClaims](ctx)
```
