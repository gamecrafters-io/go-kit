// Package discoverytest provides black-box contract validators for discovery
// interfaces, modeled after testing/fstest.
package discoverytest

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/gamecrafters-io/go-kit/discovery"
)

// TestInstancer exercises inst with concurrent subscribers, verifying that
// Watch delivers an initial event and exits promptly when a subscriber's
// context is canceled.
func TestInstancer(ctx context.Context, inst discovery.Instancer) error {
	if inst == nil {
		return errors.New("nil Instancer")
	}

	const subscribers = 4
	errs := make(chan error, subscribers)
	var wg sync.WaitGroup

	for i := range subscribers {
		wg.Go(func() {
			subCtx, cancel := context.WithCancel(ctx)
			defer cancel()

			count := 0
			for ev := range inst.Watch(subCtx) {
				if ev.Err == nil && ev.Instances == nil {
					errs <- fmt.Errorf("subscriber %d received event with nil Instances and nil Err", i)
					return
				}
				count++
				cancel()
			}
			if count == 0 {
				errs <- fmt.Errorf("subscriber %d exited without receiving an initial event", i)
			}
		})
	}

	wg.Wait()
	close(errs)

	var allErrs []error
	for err := range errs {
		allErrs = append(allErrs, err)
	}
	return errors.Join(allErrs...)
}
