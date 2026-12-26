package ratelimit

import (
	"context"
	"sync/atomic"
	"time"
)

// TokenBucket is a lock-free virtual-scheduling token bucket implementing both
// Allower and Waiter.
type TokenBucket struct {
	intervalNanos int64
	burstNanos    int64
	nextFreeNanos atomic.Int64
}

// NewTokenBucket constructs a TokenBucket replenishing ratePerSec tokens per
// second with a maximum burst capacity of burst tokens.
func NewTokenBucket(ratePerSec float64, burst int) *TokenBucket {
	if ratePerSec <= 0 {
		ratePerSec = 1
	}
	if burst < 1 {
		burst = 1
	}
	interval := max(int64(float64(time.Second)/ratePerSec), 1)
	return &TokenBucket{
		intervalNanos: interval,
		burstNanos:    interval * int64(burst),
	}
}

// Allow reports whether one token can be consumed immediately without waiting.
func (tb *TokenBucket) Allow() bool {
	_, ok := tb.reserve(time.Now(), 0)
	return ok
}

// Wait blocks until one token is acquired or ctx is canceled.
func (tb *TokenBucket) Wait(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	now := time.Now()
	maxWait := int64(1<<62 - 1)
	if deadline, ok := ctx.Deadline(); ok {
		rem := deadline.Sub(now)
		if rem < 0 {
			return context.DeadlineExceeded
		}
		maxWait = int64(rem)
	}
	waitDur, ok := tb.reserve(now, time.Duration(maxWait))
	if !ok {
		return context.DeadlineExceeded
	}
	if waitDur <= 0 {
		return nil
	}

	timer := time.NewTimer(waitDur)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (tb *TokenBucket) reserve(now time.Time, maxWait time.Duration) (time.Duration, bool) {
	nowNanos := now.UnixNano()
	minFloor := nowNanos - tb.burstNanos + tb.intervalNanos

	for {
		cur := tb.nextFreeNanos.Load()
		base := max(cur, minFloor)
		waitNanos := max(base-nowNanos, 0)
		if waitNanos > int64(maxWait) {
			return 0, false
		}
		next := base + tb.intervalNanos
		if tb.nextFreeNanos.CompareAndSwap(cur, next) {
			return time.Duration(waitNanos), true
		}
	}
}
