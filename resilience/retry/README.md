# retry

Package `retry` provides single-endpoint retry middlewares (`Middleware`) and
cross-instance load-balanced failover endpoints (`Balance`), returning a
multi-error `RetryError` that implements `Unwrap() []error`.

## Usage

```go
ep := retry.Balance(balancer, retry.Policy{
	MaxAttempts: 3,
	Timeout:     2 * time.Second,
	Backoff:     backoff.NewFullJitter(50*time.Millisecond, 500*time.Millisecond),
})
```
