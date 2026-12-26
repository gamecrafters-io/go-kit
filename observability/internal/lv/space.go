// Package lv provides a concurrent N-dimensional label-value observation space
// exposed via Go iter.Seq2 iterators.
package lv

import (
	"iter"
	"slices"
	"sync"
)

// MissingValue substitutes for a trailing odd label without a corresponding value.
const MissingValue = "unknown"

// LabelValues holds alternating key/value string pairs.
type LabelValues []string

// With returns a new LabelValues slice with additional key/value pairs appended.
// If an odd number of strings is provided, MissingValue is appended.
func (lvs LabelValues) With(more ...string) LabelValues {
	if len(more) == 0 {
		return slices.Clone(lvs)
	}
	extra := len(more)
	if extra%2 != 0 {
		extra++
	}
	out := make(LabelValues, 0, len(lvs)+extra)
	out = append(out, lvs...)
	out = append(out, more...)
	if len(more)%2 != 0 {
		out = append(out, MissingValue)
	}
	return out
}

// SeriesKey uniquely identifies a metric time series by name and ordered labels.
type SeriesKey struct {
	Name   string
	Labels LabelValues
}

type pair struct {
	label string
	value string
}

type node struct {
	mu           sync.RWMutex
	observations []float64
	children     map[pair]*node
}

// Space stores observations across an N-dimensional tree of metric names and
// ordered label-value pairs. It is safe for concurrent use.
type Space struct {
	mu    sync.RWMutex
	nodes map[string]*node
}

// NewSpace constructs an empty Space.
func NewSpace() *Space {
	return &Space{}
}

// Observe appends value to the time series identified by name and lvs.
func (s *Space) Observe(name string, lvs LabelValues, value float64) {
	s.nodeFor(name).observe(lvs, value)
}

// Add appends last+delta to the time series identified by name and lvs.
func (s *Space) Add(name string, lvs LabelValues, delta float64) {
	s.nodeFor(name).add(lvs, delta)
}

// Reset atomically swaps out all recorded observations and returns a detached
// Space snapshot safe for iteration.
func (s *Space) Reset() *Space {
	s.mu.Lock()
	defer s.mu.Unlock()
	snap := NewSpace()
	snap.nodes, s.nodes = s.nodes, nil
	return snap
}

// All returns an iterator yielding every non-empty SeriesKey and a copy of its
// recorded observations.
func (s *Space) All() iter.Seq2[SeriesKey, []float64] {
	return func(yield func(SeriesKey, []float64) bool) {
		s.mu.RLock()
		names := make([]string, 0, len(s.nodes))
		roots := make([]*node, 0, len(s.nodes))
		for name, n := range s.nodes {
			names = append(names, name)
			roots = append(roots, n)
		}
		s.mu.RUnlock()

		for i, root := range roots {
			if !root.walk(names[i], nil, yield) {
				return
			}
		}
	}
}

func (s *Space) nodeFor(name string) *node {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.nodes == nil {
		s.nodes = make(map[string]*node)
	}
	n, ok := s.nodes[name]
	if !ok {
		n = &node{}
		s.nodes[name] = n
	}
	return n
}

func (n *node) childFor(lvs LabelValues) (*node, LabelValues) {
	head := pair{label: lvs[0], value: MissingValue}
	var tail LabelValues
	if len(lvs) >= 2 {
		head.value = lvs[1]
		tail = lvs[2:]
	}
	if n.children == nil {
		n.children = make(map[pair]*node)
	}
	c, ok := n.children[head]
	if !ok {
		c = &node{}
		n.children[head] = c
	}
	return c, tail
}

func (n *node) observe(lvs LabelValues, value float64) {
	n.mu.Lock()
	if len(lvs) == 0 {
		n.observations = append(n.observations, value)
		n.mu.Unlock()
		return
	}
	child, tail := n.childFor(lvs)
	n.mu.Unlock()
	child.observe(tail, value)
}

func (n *node) add(lvs LabelValues, delta float64) {
	n.mu.Lock()
	if len(lvs) == 0 {
		val := delta
		if k := len(n.observations); k > 0 {
			val += n.observations[k-1]
		}
		n.observations = append(n.observations, val)
		n.mu.Unlock()
		return
	}
	child, tail := n.childFor(lvs)
	n.mu.Unlock()
	child.add(tail, delta)
}

func (n *node) walk(name string, prefix LabelValues, yield func(SeriesKey, []float64) bool) bool {
	n.mu.RLock()
	var obs []float64
	if len(n.observations) > 0 {
		obs = slices.Clone(n.observations)
	}
	type childEntry struct {
		p pair
		c *node
	}
	children := make([]childEntry, 0, len(n.children))
	for p, c := range n.children {
		children = append(children, childEntry{p: p, c: c})
	}
	n.mu.RUnlock()

	if len(obs) > 0 {
		key := SeriesKey{Name: name, Labels: slices.Clone(prefix)}
		if !yield(key, obs) {
			return false
		}
	}
	for _, entry := range children {
		nextPrefix := append(slices.Clone(prefix), entry.p.label, entry.p.value)
		if !entry.c.walk(name, nextPrefix, yield) {
			return false
		}
	}
	return true
}
