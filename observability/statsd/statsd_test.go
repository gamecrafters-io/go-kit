package statsd_test

import (
	"bytes"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gamecrafters-io/go-kit/observability/metrics"
	"github.com/gamecrafters-io/go-kit/observability/metricstest"
	"github.com/gamecrafters-io/go-kit/observability/statsd"
)

func TestStatsdDogstatsdAndMultiMetrics(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		sd := statsd.New("app.", nil)
		dd := statsd.NewDogstatsd("app.", nil)
		rec := metricstest.NewCounter("requests")

		multi := metrics.NewMultiCounter(
			sd.NewCounter("requests", 1.0),
			dd.NewCounter("requests", 0.5),
			rec,
			metrics.NewDiscardCounter(),
		)
		multi.With("method", "Create", "status", "200").Add(2)
		multi.With("method", "Create", "status", "200").Add(3)

		hist := metricstest.NewHistogram("duration_ms")
		tm := metrics.NewTimer(metrics.NewMultiHistogram(dd.NewTiming("duration", 1.0).With("op", "Create"), hist))
		tm.Unit(time.Millisecond)
		time.Sleep(25 * time.Millisecond)
		tm.ObserveDuration()

		if got := rec.Value("method", "Create", "status", "200"); got != 5 {
			t.Errorf("metricstest.Counter.Value() = %v, want 5", got)
		}
		if vals := hist.Values(); len(vals) != 1 || vals[0] != 25 {
			t.Errorf("metricstest.Histogram.Values() = %v, want [25]", vals)
		}

		var sdBuf bytes.Buffer
		if _, err := sd.WriteTo(&sdBuf); err != nil {
			t.Fatalf("Statsd.WriteTo() unexpected error: %v", err)
		}
		if got, want := strings.TrimSpace(sdBuf.String()), "app.requests:5|c"; got != want {
			t.Errorf("Statsd wire output = %q, want %q", got, want)
		}

		var ddBuf bytes.Buffer
		if _, err := dd.WriteTo(&ddBuf); err != nil {
			t.Fatalf("Dogstatsd.WriteTo() unexpected error: %v", err)
		}
		ddOut := ddBuf.String()
		for _, wantLine := range []string{
			"app.requests:5|c|@0.5|#method:Create,status:200",
			"app.duration:25|ms|#op:Create",
		} {
			if !strings.Contains(ddOut, wantLine) {
				t.Errorf("Dogstatsd output %q missing line %q", ddOut, wantLine)
			}
		}
	})
}
