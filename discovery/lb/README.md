# lb

Package `lb` provides lock-free client-side load balancers (`RoundRobin` and
`Random`) backed by `discovery.Endpointer[Req, Resp]`.

## Usage

```go
balancer := lb.NewRoundRobin(endpointer)
ep, err := balancer.Endpoint()
```
