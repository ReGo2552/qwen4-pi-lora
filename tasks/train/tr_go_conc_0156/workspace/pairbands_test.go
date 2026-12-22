package hexcrystal

import (
	"context"
	"errors"
	"slices"
	"testing"
)

func striped(v int) Raster { return Raster{3, 1, []int{v, v, v}, []int{v + 20, v + 20, v + 20}} }
func TestCompleteExposureOrderAndDuplicateHalves(t *testing.T) {
	ch := make(chan Capture, 16)
	out := make(chan Woven, 8)
	for _, x := range []Capture{{4, false, striped(1)}, {2, false, striped(7)}, {4, false, striped(8)}, {2, true, striped(3)}, {2, true, striped(9)}, {4, true, striped(5)}, {2, false, striped(6)}, {7, true, striped(1)}} {
		ch <- x
	}
	close(ch)
	if e := PairBands(context.Background(), ch, out); e != nil {
		t.Fatal(e)
	}
	if len(out) != 2 {
		t.Fatalf("expected exactly two complete exposures, got %d", len(out))
	}
	for _, want := range []struct {
		id        uint64
		pix, mask []int
	}{{2, []int{7, 3, 7}, []int{27, 23, 27}}, {4, []int{1, 5, 1}, []int{21, 25, 21}}} {
		x := <-out
		if x.Epoch != want.id || !slices.Equal(x.Sheet.Pixels, want.pix) || !slices.Equal(x.Sheet.Guide, want.mask) {
			t.Fatal("mixed exposures", x, want)
		}
	}
}
func TestMalformedMatchingBandsDoNotPublish(t *testing.T) {
	ch := make(chan Capture, 2)
	out := make(chan Woven, 1)
	ch <- Capture{6, true, patterned(2, 2)}
	ch <- Capture{6, false, patterned(1, 4)}
	close(ch)
	if e := PairBands(context.Background(), ch, out); !errors.Is(e, ErrShape) || len(out) != 0 {
		t.Fatal("mismatched frame published", e)
	}
}
func TestBlockedLoomOutputObservesCancellation(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	in := make(chan Capture)
	out := make(chan Woven)
	done := make(chan error, 1)
	go func() { done <- PairBands(ctx, in, out) }()
	in <- Capture{5, true, striped(1)}
	in <- Capture{5, false, striped(2)}
	stop()
	if e := <-done; !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
