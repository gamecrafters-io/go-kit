# statsd

Package `statsd` provides buffered StatsD and Datadog DogStatsD push metrics
backends that aggregate observations in memory and flush them periodically over
auto-reconnecting sockets.

## Usage

```go
sd := statsd.NewDogstatsd("orders.", logger)
reqs := sd.NewCounter("requests_total", 1.0)
go func() { _ = sd.SendLoop(ctx, 5*time.Second, "udp", "127.0.0.1:8125") }()
```
