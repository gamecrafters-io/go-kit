package statsd_test

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/gamecrafters-io/go-kit/observability/statsd"
)

func ExampleNewDogstatsd() {
	dd := statsd.NewDogstatsd("orders.", nil)
	c := dd.NewCounter("created", 1.0)
	c.With("region", "us-west").Add(4)

	var buf bytes.Buffer
	_, _ = dd.WriteTo(&buf)
	fmt.Println(strings.TrimSpace(buf.String()))

	// Output:
	// orders.created:4|c|#region:us-west
}
