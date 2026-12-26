# backoff

Package `backoff` provides lock-free retry and reconnection delay strategies
(`Constant`, `Exponential`, `FullJitter`, and `EqualJitter`) powered by
`math/rand/v2`.

## Usage

```go
b := backoff.NewFullJitter(100*time.Millisecond, 10*time.Second)
delay := b.Duration(attempt)
```
