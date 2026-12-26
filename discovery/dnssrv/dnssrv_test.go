package dnssrv_test

import (
	"context"
	"net"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gamecrafters-io/go-kit/discovery/discoverytest"
	"github.com/gamecrafters-io/go-kit/discovery/dnssrv"
)

func TestInstancerRefreshInSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var round atomic.Int32
		lookup := func(_ context.Context, _, _, _ string) (string, []*net.SRV, error) {
			if round.Add(1) == 1 {
				return "", []*net.SRV{{Target: "10.0.0.1", Port: 8080}}, nil
			}
			return "", []*net.SRV{
				{Target: "10.0.0.2", Port: 8080},
				{Target: "10.0.0.1", Port: 8080},
			}, nil
		}

		inst := dnssrv.NewInstancer("_api._tcp.local", 10*time.Second, nil, dnssrv.WithLookup(lookup))
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		done := make(chan error, 1)
		go func() {
			done <- inst.Run(ctx)
		}()

		synctest.Wait()
		if err := discoverytest.TestInstancer(ctx, inst); err != nil {
			t.Fatalf("TestInstancer() = %v, want nil", err)
		}

		time.Sleep(10 * time.Second)
		synctest.Wait()

		subCtx, subCancel := context.WithCancel(ctx)
		defer subCancel()
		var got []string
		for ev := range inst.Watch(subCtx) {
			got = ev.Instances
			subCancel()
		}
		want := []string{"10.0.0.1:8080", "10.0.0.2:8080"}
		if !slices.Equal(got, want) {
			t.Errorf("Watch() after TTL = %v, want %v", got, want)
		}

		cancel()
		synctest.Wait()
		if err := <-done; err != context.Canceled {
			t.Errorf("Run() exit error = %v, want %v", err, context.Canceled)
		}
	})
}
