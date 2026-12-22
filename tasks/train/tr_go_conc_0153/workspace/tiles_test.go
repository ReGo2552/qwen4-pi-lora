package maskrebuild

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
)

func patterned(h, w int) Raster {
	r := Raster{Height: h, Width: w, Pixels: make([]int, h*w), Guide: make([]int, h*w)}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			r.Pixels[i] = (3*y + 5*x + 10) % 12
			r.Guide[i] = (2*y + x + 10) % 9
		}
	}
	return r
}
func TestTilingAudit(t *testing.T) {
	for _, h := range []int{1, 2, 5, 7} {
		for _, lanes := range []int{0, 1, 2, 3, 11} {
			for _, ticks := range []int{0, 1, 3} {
				t.Run(fmt.Sprintf("%dx%d/%d", h, lanes, ticks), func(t *testing.T) {
					input := patterned(h, 4)
					old := input.cloned()
					var mu sync.Mutex
					visits := make([][]int, ticks)
					invocations := make([]int, ticks)
					for k := range visits {
						visits[k] = make([]int, h)
					}
					hook := func(ctx context.Context, ph, a, b int) error {
						mu.Lock()
						defer mu.Unlock()
						if ph < 0 || ph >= ticks || a < 0 || a >= b || b > h {
							return fmt.Errorf("invalid tile %d [%d,%d)", ph, a, b)
						}
						invocations[ph]++
						for y := a; y < b; y++ {
							visits[ph][y]++
						}
						return nil
					}
					dst, err := Develop(context.Background(), input, ticks, lanes, hook)
					if err != nil {
						t.Fatal(err)
					}
					for ph, rows := range visits {
						if invocations[ph] != min(h, max(1, lanes)) {
							t.Fatalf("tick %d launched %d tiles for %d rows/%d lanes", ph, invocations[ph], h, lanes)
						}
						for y, count := range rows {
							if count != 1 {
								t.Fatalf("tick %d row %d has %d owners", ph, y, count)
							}
						}
					}
					dst.Guide[0]++
					dst.Pixels[0]++
					if !slices.Equal(old.Pixels, input.Pixels) || !slices.Equal(old.Guide, input.Guide) {
						t.Fatal("the returned planes own or overwrite the input buffers")
					}
				})
			}
		}
	}
}
func TestFailureIsNotAnImage(t *testing.T) {
	want := errors.New("studio sensor offline")
	var mu sync.Mutex
	callbacks := 0
	dst, err := Develop(context.Background(), patterned(7, 3), 3, 3, func(ctx context.Context, tick, lo, hi int) error {
		mu.Lock()
		callbacks++
		mu.Unlock()
		if lo == 0 {
			return want
		}
		<-ctx.Done()
		return ctx.Err()
	})
	if !errors.Is(err, want) || dst.Pixels != nil || dst.Guide != nil {
		t.Fatalf("failure returned image=%v and error=%v", dst, err)
	}
	mu.Lock()
	got := callbacks
	mu.Unlock()
	if got != 3 {
		t.Fatalf("returned without joining every first-phase lane: got %d callbacks", got)
	}
}
func TestCanceledBeforeFirstTick(t *testing.T) {
	c, stop := context.WithCancel(context.Background())
	stop()
	for _, ticks := range []int{0, 1} {
		out, e := Develop(c, patterned(1, 2), ticks, 2, nil)
		if !errors.Is(e, context.Canceled) || out.Pixels != nil {
			t.Fatalf("ticks=%d: %v %v", ticks, out, e)
		}
	}
}
func TestInvalidPlanes(t *testing.T) {
	for _, r := range []Raster{
		{Height: -1, Width: 2}, {Height: 1, Width: 0}, {Height: 1, Width: 1025},
		{Height: 1, Width: 1, Pixels: []int{1}}, {Height: 1, Width: 1, Guide: []int{0}},
		{Height: 1, Width: 1, Pixels: []int{-1}, Guide: []int{1}},
		{Height: 1, Width: 1, Pixels: []int{255}, Guide: []int{256}},
	} {
		got, err := Develop(context.Background(), r, 0, 1, nil)
		if !errors.Is(err, ErrShape) || got.Pixels != nil {
			t.Errorf("%+v => %v, %v", r, got, err)
		}
	}
}
