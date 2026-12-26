package lv_test

import (
	"slices"
	"testing"

	"github.com/gamecrafters-io/go-kit/observability/internal/lv"
)

func TestSpaceObserveResetAndAll(t *testing.T) {
	sp := lv.NewSpace()
	lvs := lv.LabelValues{}.With("method", "Create")
	sp.Observe("latency", lvs, 12.5)
	sp.Observe("latency", lvs, 17.5)
	sp.Add("gauge", lvs, 3)
	sp.Add("gauge", lvs, 2)

	snap := sp.Reset()

	// Original space must now be empty.
	emptyCount := 0
	for range sp.All() {
		emptyCount++
	}
	if emptyCount != 0 {
		t.Errorf("Reset() original space series count = %d, want 0", emptyCount)
	}

	got := make(map[string][]float64)
	for key, vals := range snap.All() {
		got[key.Name] = vals
		if !slices.Equal(key.Labels, lv.LabelValues{"method", "Create"}) {
			t.Errorf("SeriesKey.Labels = %v, want [method Create]", key.Labels)
		}
	}
	if !slices.Equal(got["latency"], []float64{12.5, 17.5}) {
		t.Errorf("latency observations = %v, want [12.5 17.5]", got["latency"])
	}
	if !slices.Equal(got["gauge"], []float64{3, 5}) {
		t.Errorf("gauge observations = %v, want [3 5]", got["gauge"])
	}
}
