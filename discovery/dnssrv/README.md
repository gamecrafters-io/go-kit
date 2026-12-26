# dnssrv

Package `dnssrv` resolves DNS SRV records on a periodic schedule and publishes
`host:port` endpoints through `discovery.Instancer`.

## Usage

```go
inst := dnssrv.NewInstancer("_orders._tcp.example.internal", 15*time.Second, logger)
go func() { _ = inst.Run(ctx) }()
```
