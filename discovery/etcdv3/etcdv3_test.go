package etcdv3_test

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/gamecrafters-io/go-kit/discovery/discoverytest"
	"github.com/gamecrafters-io/go-kit/discovery/etcdv3"
)

type fakeEtcdClient struct {
	mu      sync.Mutex
	kv      map[string]string
	watches []chan<- struct{}
}

func newFakeEtcdClient() *fakeEtcdClient {
	return &fakeEtcdClient{kv: make(map[string]string)}
}

func (f *fakeEtcdClient) GetEntries(_ context.Context, prefix string) ([]string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for k, v := range f.kv {
		if strings.HasPrefix(k, prefix) {
			out = append(out, v)
		}
	}
	return out, nil
}

func (f *fakeEtcdClient) WatchPrefix(ctx context.Context, _ string, notify chan<- struct{}) error {
	f.mu.Lock()
	f.watches = append(f.watches, notify)
	f.mu.Unlock()
	<-ctx.Done()
	return ctx.Err()
}

func (f *fakeEtcdClient) Register(_ context.Context, s etcdv3.Service) error {
	f.mu.Lock()
	f.kv[s.Key] = s.Value
	watches := slices.Clone(f.watches)
	f.mu.Unlock()
	for _, w := range watches {
		select {
		case w <- struct{}{}:
		default:
		}
	}
	return nil
}

func (f *fakeEtcdClient) Deregister(_ context.Context, s etcdv3.Service) error {
	f.mu.Lock()
	delete(f.kv, s.Key)
	watches := slices.Clone(f.watches)
	f.mu.Unlock()
	for _, w := range watches {
		select {
		case w <- struct{}{}:
		default:
		}
	}
	return nil
}

func TestEtcdInstancerAndRegistrarLifecycleSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fc := newFakeEtcdClient()
		reg1 := etcdv3.NewRegistrar(fc, etcdv3.Service{Key: "/svc/1", Value: "10.0.0.1:9000"}, nil)
		reg2 := etcdv3.NewRegistrar(fc, etcdv3.Service{Key: "/svc/2", Value: "10.0.0.2:9000"}, nil)

		if err := reg1.Register(t.Context()); err != nil {
			t.Fatalf("reg1.Register() unexpected error: %v", err)
		}

		inst := etcdv3.NewInstancer(fc, "/svc/", nil)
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

		if err := reg2.Register(ctx); err != nil {
			t.Fatalf("reg2.Register() unexpected error: %v", err)
		}
		synctest.Wait()

		readOnce := func() []string {
			subCtx, subCancel := context.WithCancel(ctx)
			defer subCancel()
			for ev := range inst.Watch(subCtx) {
				return ev.Instances
			}
			return nil
		}

		if got, want := readOnce(), []string{"10.0.0.1:9000", "10.0.0.2:9000"}; !slices.Equal(got, want) {
			t.Errorf("instances after reg2 = %v, want %v", got, want)
		}

		if err := reg1.Deregister(ctx); err != nil {
			t.Fatalf("reg1.Deregister() unexpected error: %v", err)
		}
		synctest.Wait()

		if got, want := readOnce(), []string{"10.0.0.2:9000"}; !slices.Equal(got, want) {
			t.Errorf("instances after reg1 deregister = %v, want %v", got, want)
		}

		cancel()
		synctest.Wait()
		<-done
	})
}
