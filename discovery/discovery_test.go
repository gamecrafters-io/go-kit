package discovery_test

import (
	"context"
	"errors"
	"io"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gamecrafters-io/go-kit/discovery"
	"github.com/gamecrafters-io/go-kit/discovery/discoverytest"
	"github.com/gamecrafters-io/go-kit/endpoint"
)

type spyCloser struct {
	closed atomic.Int32
}

func (c *spyCloser) Close() error {
	c.closed.Add(1)
	return nil
}

func TestEndpointCacheInvalidateOnErrorSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		src := discovery.NewBroadcastCache()
		src.Update(discovery.Event{Instances: []string{"10.0.0.2:80", "10.0.0.1:80"}})

		if err := discoverytest.TestInstancer(t.Context(), src); err != nil {
			t.Fatalf("TestInstancer() = %v, want nil", err)
		}

		closers := make(map[string]*spyCloser)
		factory := func(instance string) (endpoint.Endpoint[struct{}, string], io.Closer, error) {
			sc := &spyCloser{}
			closers[instance] = sc
			ep := func(_ context.Context, _ struct{}) (string, error) {
				return instance, nil
			}
			return ep, sc, nil
		}

		cache := discovery.NewEndpointCache(
			src,
			factory,
			nil,
			discovery.InvalidateOnError(30*time.Second),
		)

		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		runDone := make(chan error, 1)
		go func() {
			runDone <- cache.Run(ctx)
		}()

		synctest.Wait()
		eps, err := cache.Endpoints()
		if err != nil || len(eps) != 2 {
			t.Fatalf("Endpoints() initial = (len=%d, err=%v), want (len=2, nil)", len(eps), err)
		}
		firstHost, _ := eps[0](ctx, struct{}{})
		if firstHost != "10.0.0.1:80" {
			t.Errorf("Endpoints()[0] = %q, want lexicographically first %q", firstHost, "10.0.0.1:80")
		}

		// Remove 10.0.0.2:80 and verify its Closer runs immediately.
		src.Update(discovery.Event{Instances: []string{"10.0.0.1:80"}})
		synctest.Wait()
		if got := closers["10.0.0.2:80"].closed.Load(); got != 1 {
			t.Errorf("removed instance closer count = %d, want 1", got)
		}

		// Emit discovery backend error; grace period is 30s.
		errBackend := errors.New("etcd unreachable")
		src.Update(discovery.Event{Err: errBackend})
		synctest.Wait()

		time.Sleep(30*time.Second - time.Nanosecond)
		synctest.Wait()
		eps, err = cache.Endpoints()
		if err != nil || len(eps) != 1 {
			t.Errorf("Endpoints() at 29.999999999s = (len=%d, err=%v), want (len=1, nil)", len(eps), err)
		}

		// Advance 1ns past the 30s grace deadline.
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		eps, err = cache.Endpoints()
		if !errors.Is(err, errBackend) || len(eps) != 0 {
			t.Errorf("Endpoints() at 30s = (len=%d, err=%v), want (len=0, %v)", len(eps), err, errBackend)
		}
		if got := closers["10.0.0.1:80"].closed.Load(); got != 1 {
			t.Errorf("expired instance closer count = %d, want 1", got)
		}

		// Recover with healthy update.
		src.Update(discovery.Event{Instances: []string{"10.0.0.3:80"}})
		synctest.Wait()
		eps, err = cache.Endpoints()
		if err != nil || len(eps) != 1 {
			t.Errorf("Endpoints() after recovery = (len=%d, err=%v), want (len=1, nil)", len(eps), err)
		}

		cancel()
		synctest.Wait()
		if exitErr := <-runDone; !errors.Is(exitErr, context.Canceled) {
			t.Errorf("Run() exit = %v, want %v", exitErr, context.Canceled)
		}
	})
}

func BenchmarkEndpointCacheRead(b *testing.B) {
	src := discovery.NewFixedInstancer("10.0.0.1:80", "10.0.0.2:80")
	cache := discovery.NewEndpointCache(
		src,
		func(instance string) (endpoint.Endpoint[int, int], io.Closer, error) {
			return func(_ context.Context, v int) (int, error) { return v, nil }, nil, nil
		},
		nil,
	)

	ctx, cancel := context.WithCancel(b.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = cache.Run(ctx)
	}()
	for {
		eps, _ := cache.Endpoints()
		if len(eps) == 2 {
			break
		}
		time.Sleep(time.Millisecond)
	}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			eps, err := cache.Endpoints()
			if err != nil || len(eps) != 2 {
				b.Errorf("Endpoints() = (%d, %v), want (2, nil)", len(eps), err)
			}
		}
	})
	b.StopTimer()
	cancel()
	<-done
}
