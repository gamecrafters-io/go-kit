package netconn_test

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gamecrafters-io/go-kit/observability/internal/netconn"
	"github.com/gamecrafters-io/go-kit/resilience/backoff"
)

func TestManagerReconnectAndCleanShutdownSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var dials atomic.Int32
		serverReads := make(chan string, 4)

		dialer := func(_ context.Context, _, _ string) (net.Conn, error) {
			n := dials.Add(1)
			if n == 2 {
				return nil, errors.New("temporary network outage")
			}
			srv, cli := net.Pipe()
			go func() {
				buf := make([]byte, 64)
				k, err := srv.Read(buf)
				if err == nil {
					serverReads <- string(buf[:k])
				}
				_ = srv.Close()
			}()
			return cli, nil
		}

		mgr := netconn.NewManager(
			"tcp",
			"statsd.local:8125",
			nil,
			netconn.WithDialer(dialer),
			netconn.WithBackoff(backoff.NewConstant(2*time.Second)),
		)

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		done := make(chan error, 1)
		go func() {
			done <- mgr.Run(ctx)
		}()

		synctest.Wait()

		// First write succeeds on dial #1, after which server closes the pipe.
		if _, err := mgr.Write([]byte("metric.one:1|c")); err != nil {
			t.Fatalf("first Write() unexpected error: %v", err)
		}
		if got := <-serverReads; got != "metric.one:1|c" {
			t.Errorf("first server read = %q, want %q", got, "metric.one:1|c")
		}
		synctest.Wait()

		// Next write fails because srv closed the pipe, triggering dial #2 (which fails) and 2s backoff.
		if _, err := mgr.Write([]byte("broken")); err == nil {
			t.Fatal("Write() on closed pipe succeeded, want error")
		}
		synctest.Wait()

		// Advance virtual clock by 2s so dial #3 succeeds.
		time.Sleep(2 * time.Second)
		synctest.Wait()

		if _, err := mgr.Write([]byte("metric.two:1|c")); err != nil {
			t.Fatalf("Write() after reconnect unexpected error: %v", err)
		}
		if got := <-serverReads; got != "metric.two:1|c" {
			t.Errorf("reconnected server read = %q, want %q", got, "metric.two:1|c")
		}

		cancel()
		synctest.Wait()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("Run() exit = %v, want %v", err, context.Canceled)
		}
	})
}
