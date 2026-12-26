# etcdv3

Package `etcdv3` implements `discovery.Instancer` and `discovery.Registrar`
over Etcd v3 (`go.etcd.io/etcd/client/v3`) prefix watching and TTL leases.

## Usage

```go
inst := etcdv3.NewInstancer(client, "/services/orders/", logger)
go func() { _ = inst.Run(ctx) }()
```
