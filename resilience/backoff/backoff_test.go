package backoff_test

import (
	"testing"
	"time"

	"github.com/gamecrafters-io/go-kit/resilience/backoff"
)

func TestExponentialAndJitterBounds(t *testing.T) {
	exp := backoff.NewExponential(100*time.Millisecond, time.Second)
	cases := []struct {
		attempt int
		want    time.Duration
	}{
		{attempt: 0, want: 0},
		{attempt: 1, want: 100 * time.Millisecond},
		{attempt: 2, want: 200 * time.Millisecond},
		{attempt: 3, want: 400 * time.Millisecond},
		{attempt: 4, want: 800 * time.Millisecond},
		{attempt: 5, want: time.Second},
		{attempt: 100, want: time.Second},
	}
	for _, tc := range cases {
		if got := exp.Duration(tc.attempt); got != tc.want {
			t.Errorf("Exponential.Duration(%d) = %v, want %v", tc.attempt, got, tc.want)
		}
	}

	full := backoff.NewFullJitter(100*time.Millisecond, time.Second)
	equal := backoff.NewEqualJitter(100*time.Millisecond, time.Second)
	for range 50 {
		if d := full.Duration(5); d < 0 || d > time.Second {
			t.Errorf("FullJitter.Duration(5) = %v, want in [0, 1s]", d)
		}
		if d := equal.Duration(5); d < 500*time.Millisecond || d > time.Second {
			t.Errorf("EqualJitter.Duration(5) = %v, want in [500ms, 1s]", d)
		}
	}

	cst := backoff.NewConstant(250 * time.Millisecond)
	if got := cst.Duration(3); got != 250*time.Millisecond {
		t.Errorf("Constant.Duration(3) = %v, want 250ms", got)
	}
}
