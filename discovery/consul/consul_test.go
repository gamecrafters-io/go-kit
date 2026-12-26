package consul_test

import (
	"context"
	"slices"
	"sync"
	"testing"
	"testing/synctest"

	consulapi "github.com/hashicorp/consul/api"

	"github.com/gamecrafters-io/go-kit/discovery/consul"
	"github.com/gamecrafters-io/go-kit/discovery/discoverytest"
)

type fakeConsulClient struct {
	mu      sync.Mutex
	index   uint64
	entries map[string]*consulapi.AgentServiceRegistration
	wakeCh  chan struct{}
}

func newFakeConsulClient() *fakeConsulClient {
	return &fakeConsulClient{
		index:   1,
		entries: make(map[string]*consulapi.AgentServiceRegistration),
		wakeCh:  make(chan struct{}),
	}
}

func (f *fakeConsulClient) Service(ctx context.Context, service, _ string, _ bool, q *consulapi.QueryOptions) ([]*consulapi.ServiceEntry, *consulapi.QueryMeta, error) {
	for {
		f.mu.Lock()
		curIdx := f.index
		wake := f.wakeCh
		if q == nil || q.WaitIndex < curIdx {
			var out []*consulapi.ServiceEntry
			for _, reg := range f.entries {
				if reg.Name == service {
					out = append(out, &consulapi.ServiceEntry{
						Service: &consulapi.AgentService{
							ID:      reg.ID,
							Service: reg.Name,
							Address: reg.Address,
							Port:    reg.Port,
							Tags:    reg.Tags,
						},
					})
				}
			}
			f.mu.Unlock()
			return out, &consulapi.QueryMeta{LastIndex: curIdx}, nil
		}
		f.mu.Unlock()

		select {
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		case <-wake:
		}
	}
}

func (f *fakeConsulClient) Register(_ context.Context, r *consulapi.AgentServiceRegistration) error {
	f.mu.Lock()
	f.entries[r.ID] = r
	f.index++
	oldWake := f.wakeCh
	f.wakeCh = make(chan struct{})
	f.mu.Unlock()
	close(oldWake)
	return nil
}

func (f *fakeConsulClient) Deregister(_ context.Context, serviceID string) error {
	f.mu.Lock()
	delete(f.entries, serviceID)
	f.index++
	oldWake := f.wakeCh
	f.wakeCh = make(chan struct{})
	f.mu.Unlock()
	close(oldWake)
	return nil
}

func TestConsulBlockingQueryAndRegistrarSynctest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		fc := newFakeConsulClient()
		reg1 := consul.NewRegistrar(fc, &consulapi.AgentServiceRegistration{
			ID:      "orders-1",
			Name:    "orders",
			Address: "10.1.0.1",
			Port:    8080,
			Tags:    []string{"v1", "primary"},
		}, nil)
		reg2 := consul.NewRegistrar(fc, &consulapi.AgentServiceRegistration{
			ID:      "orders-2",
			Name:    "orders",
			Address: "10.1.0.2",
			Port:    8080,
			Tags:    []string{"v1"}, // missing "primary" tag
		}, nil)

		if err := reg1.Register(t.Context()); err != nil {
			t.Fatalf("reg1.Register() unexpected error: %v", err)
		}
		if err := reg2.Register(t.Context()); err != nil {
			t.Fatalf("reg2.Register() unexpected error: %v", err)
		}

		inst := consul.NewInstancer(fc, "orders", []string{"v1", "primary"}, true, nil)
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

		subCtx, subCancel := context.WithCancel(ctx)
		defer subCancel()
		var got []string
		for ev := range inst.Watch(subCtx) {
			got = ev.Instances
			subCancel()
		}
		if want := []string{"10.1.0.1:8080"}; !slices.Equal(got, want) {
			t.Errorf("filtered instances = %v, want %v", got, want)
		}

		if err := reg1.Deregister(ctx); err != nil {
			t.Fatalf("reg1.Deregister() unexpected error: %v", err)
		}
		synctest.Wait()

		subCtx2, subCancel2 := context.WithCancel(ctx)
		defer subCancel2()
		for ev := range inst.Watch(subCtx2) {
			got = ev.Instances
			subCancel2()
		}
		if len(got) != 0 {
			t.Errorf("instances after deregister = %v, want empty", got)
		}

		cancel()
		synctest.Wait()
		<-done
	})
}
