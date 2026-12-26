# consul

Package `consul` implements `discovery.Instancer` and `discovery.Registrar`
over HashiCorp Consul (`hashicorp/consul/api`) blocking queries and agent
service registrations.

## Usage

```go
inst := consul.NewInstancer(client, "orders", []string{"v1"}, true, logger)
go func() { _ = inst.Run(ctx) }()
```
