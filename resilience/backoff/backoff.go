// Package backoff provides delay calculation strategies for retries and reconnections.
package backoff

import (
	"math/rand/v2"
	"time"
)

// Strategy computes the wait duration before a 1-based retry attempt.
type Strategy interface {
	Duration(attempt int) time.Duration
}

// StrategyFunc adapts a function to the Strategy interface.
type StrategyFunc func(attempt int) time.Duration

// Duration calls f(attempt).
func (f StrategyFunc) Duration(attempt int) time.Duration {
	return f(attempt)
}

// Constant returns a fixed delay for every positive attempt.
type Constant struct {
	delay time.Duration
}

// NewConstant returns a Constant backoff strategy with delay d.
func NewConstant(d time.Duration) *Constant {
	return &Constant{delay: max(d, 0)}
}

// Duration returns the constant delay, or 0 if attempt <= 0.
func (c *Constant) Duration(attempt int) time.Duration {
	if attempt <= 0 {
		return 0
	}
	return c.delay
}

// Exponential doubles the base delay on each attempt up to maxDelay.
type Exponential struct {
	base     time.Duration
	maxDelay time.Duration
}

// NewExponential returns a deterministic Exponential backoff strategy.
func NewExponential(base, maxDelay time.Duration) *Exponential {
	base = max(base, 0)
	if maxDelay < base {
		maxDelay = base
	}
	return &Exponential{base: base, maxDelay: maxDelay}
}

// Duration returns min(base * 2^(attempt-1), maxDelay).
func (e *Exponential) Duration(attempt int) time.Duration {
	return expCap(e.base, e.maxDelay, attempt)
}

// FullJitter picks a uniform random duration in [0, min(base*2^(attempt-1), maxDelay)].
type FullJitter struct {
	base     time.Duration
	maxDelay time.Duration
}

// NewFullJitter returns a concurrent-safe FullJitter backoff strategy.
func NewFullJitter(base, maxDelay time.Duration) *FullJitter {
	base = max(base, 0)
	if maxDelay < base {
		maxDelay = base
	}
	return &FullJitter{base: base, maxDelay: maxDelay}
}

// Duration returns a uniformly jittered backoff duration for attempt.
func (j *FullJitter) Duration(attempt int) time.Duration {
	capDelay := expCap(j.base, j.maxDelay, attempt)
	if capDelay <= 0 {
		return 0
	}
	return rand.N(capDelay + 1)
}

// EqualJitter returns half of the capped exponential delay plus uniform jitter
// over the remaining half.
type EqualJitter struct {
	base     time.Duration
	maxDelay time.Duration
}

// NewEqualJitter returns a concurrent-safe EqualJitter backoff strategy.
func NewEqualJitter(base, maxDelay time.Duration) *EqualJitter {
	base = max(base, 0)
	if maxDelay < base {
		maxDelay = base
	}
	return &EqualJitter{base: base, maxDelay: maxDelay}
}

// Duration returns an equal-jittered backoff duration for attempt.
func (j *EqualJitter) Duration(attempt int) time.Duration {
	capDelay := expCap(j.base, j.maxDelay, attempt)
	if capDelay <= 0 {
		return 0
	}
	half := capDelay / 2
	rem := capDelay - half
	if rem <= 0 {
		return half
	}
	return half + rand.N(rem+1)
}

func expCap(base, maxDelay time.Duration, attempt int) time.Duration {
	if attempt <= 0 || base <= 0 {
		return 0
	}
	d := base
	for i := 1; i < attempt; i++ {
		if d >= maxDelay || d > maxDelay/2 {
			return maxDelay
		}
		d *= 2
	}
	return min(d, maxDelay)
}
