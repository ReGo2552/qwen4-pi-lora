package sandparcel

import (
	"context"
	"slices"
	"testing"
)

func TestUnacceptedTopplesAreNotCommitted(t *testing.T) {
	r := Raster{1, 1, []int{12}, []int{0}}
	ch := make(chan Raster)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	type rec struct {
		end Raster
		n   int
		err error
	}
	ret := make(chan rec, 1)
	go func() { f, n, e := RelaxFilm(ctx, r, 1, 4, ch); ret <- rec{f, n, e} }()
	got := <-ch
	if !slices.Equal(got.Pixels, []int{8}) {
		t.Fatalf("first topple: %v", got.Pixels)
	}
	got.Pixels[0] = 77
	stop()
	z := <-ret
	if z.n != 1 || z.err != context.Canceled || !slices.Equal(z.end.Pixels, []int{8}) {
		t.Fatalf("acknowledged prefix: %+v", z)
	}
}
