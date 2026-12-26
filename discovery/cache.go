package discovery

import (
	"context"
	"iter"
	"slices"
	"sync"
)

type subscriber struct {
	mu      sync.Mutex
	pending Event
	hasData bool
	notify  chan struct{}
}

func (s *subscriber) push(ev Event) {
	s.mu.Lock()
	s.pending = cloneEvent(ev)
	s.hasData = true
	s.mu.Unlock()

	select {
	case s.notify <- struct{}{}:
	default:
	}
}

func (s *subscriber) pop() (Event, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.hasData {
		return Event{}, false
	}
	ev := s.pending
	s.pending = Event{}
	s.hasData = false
	return ev, true
}

// BroadcastCache stores the latest discovery Event and broadcasts updates to
// concurrent Watch subscribers without allowing slow readers to block writers.
// It is safe for concurrent use.
type BroadcastCache struct {
	mu          sync.Mutex
	state       Event
	initialized bool
	subs        map[*subscriber]struct{}
}

// NewBroadcastCache creates an empty BroadcastCache ready to receive updates.
func NewBroadcastCache() *BroadcastCache {
	return &BroadcastCache{
		subs: make(map[*subscriber]struct{}),
	}
}

// NewFixedInstancer returns a BroadcastCache pre-populated with static instances.
func NewFixedInstancer(instances ...string) *BroadcastCache {
	c := NewBroadcastCache()
	c.Update(Event{Instances: instances})
	return c
}

// Update stores event (sorting and deduplicating non-error instance lists) and
// notifies all active Watch iterators.
func (c *BroadcastCache) Update(event Event) {
	cloned := cloneEvent(event)
	if cloned.Err == nil {
		slices.Sort(cloned.Instances)
		cloned.Instances = slices.Compact(cloned.Instances)
	}

	c.mu.Lock()
	if c.initialized && cloned.Err == nil && c.state.Err == nil && slices.Equal(c.state.Instances, cloned.Instances) {
		c.mu.Unlock()
		return
	}
	c.state = cloned
	c.initialized = true
	targets := make([]*subscriber, 0, len(c.subs))
	for sub := range c.subs {
		targets = append(targets, sub)
	}
	c.mu.Unlock()

	for _, sub := range targets {
		sub.push(cloned)
	}
}

// State returns a copy of the latest Event stored in the cache.
func (c *BroadcastCache) State() (Event, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.initialized {
		return Event{}, false
	}
	return cloneEvent(c.state), true
}

// Watch implements Instancer, yielding the current state (if any) followed by
// subsequent updates until ctx is canceled or the caller breaks from the loop.
func (c *BroadcastCache) Watch(ctx context.Context) iter.Seq[Event] {
	return func(yield func(Event) bool) {
		if ctx.Err() != nil {
			return
		}
		sub := &subscriber{
			notify: make(chan struct{}, 1),
		}

		c.mu.Lock()
		c.subs[sub] = struct{}{}
		if c.initialized {
			sub.pending = cloneEvent(c.state)
			sub.hasData = true
			sub.notify <- struct{}{}
		}
		c.mu.Unlock()

		defer func() {
			c.mu.Lock()
			delete(c.subs, sub)
			c.mu.Unlock()
		}()

		for {
			select {
			case <-ctx.Done():
				return
			case <-sub.notify:
				ev, ok := sub.pop()
				if !ok {
					continue
				}
				if !yield(ev) {
					return
				}
			}
		}
	}
}

func cloneEvent(ev Event) Event {
	if ev.Instances == nil {
		return Event{Err: ev.Err}
	}
	cp := make([]string, len(ev.Instances))
	copy(cp, ev.Instances)
	return Event{Instances: cp, Err: ev.Err}
}
