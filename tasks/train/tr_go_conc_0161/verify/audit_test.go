package corkedge

import (
	"context"
	"errors"
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestPrivateCompleteFrames(t *testing.T) {
	cases := []struct {
		rows, cols, ticks   int
		data, guide, result []int
	}{
		{
			2,
			2,
			1,
			[]int{0, 0, 0, 7},
			[]int{0, 7, 5, 0},
			[]int{0, 0, 0, 7},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{8, 4, 4, 4, 8, 4, 7, 3, 2, 3, 8, 2, 8, 8, 3, 3, 2, 6, 8, 8, 8},
			[]int{1, 1, 1, 0, 1, 1, 1, 1, 1, 2, 1, 1, 1, 1, 0, 0, 1, 1, 1, 1, 1},
		},
		{
			7,
			3,
			3,
			[]int{2, 5, 0, 4, 7, 2, 6, 1, 4, 0, 3, 6, 2, 5, 0, 4, 7, 2, 6, 1, 4},
			[]int{6, 8, 2, 4, 8, 2, 0, 2, 0, 1, 2, 5, 6, 1, 0, 5, 3, 6, 5, 4, 4},
			[]int{1, 2, 2, 3, 3, 0, 2, 1, 1, 2, 2, 2, 2, 3, 3, 4, 4, 4, 0, 2, 2},
		},
		{
			5,
			5,
			4,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{7, 6, 5, 8, 2, 7, 2, 2, 2, 0, 3, 8, 7, 4, 1, 1, 8, 5, 7, 2, 8, 1, 3, 7, 1},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			4,
			7,
			1,
			[]int{0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5},
			[]int{2, 7, 8, 2, 7, 2, 2, 7, 1, 5, 5, 0, 4, 8, 2, 6, 5, 2, 6, 5, 4, 2, 3, 7, 4, 2, 8, 8},
			[]int{5, 0, 5, 5, 0, 5, 5, 0, 0, 0, 0, 5, 5, 5, 5, 5, 0, 5, 5, 0, 5, 5, 0, 0, 5, 5, 5, 5},
		},
		{
			6,
			2,
			2,
			[]int{8, 10, 0, 5, 8, 10, 11, 7, 7, 5, 3, 11},
			[]int{3, 3, 7, 8, 5, 1, 4, 5, 3, 3, 8, 1},
			[]int{7, 0, 1, 1, 9, 7, 3, 3, 3, 4, 4, 0},
		},
		{
			3,
			3,
			3,
			[]int{7, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{4, 2, 7, 7, 5, 2, 8, 2, 4},
			[]int{0, 0, 0, 0, 7, 7, 7, 7, 7},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{7, 1, 4, 3, 8, 2, 0, 5, 7, 4, 2, 7, 4, 0, 6, 4},
			[]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			5,
			6,
			1,
			[]int{2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1},
			[]int{2, 2, 2, 4, 3, 6, 4, 1, 7, 5, 4, 7, 6, 1, 7, 5, 7, 8, 4, 8, 2, 0, 5, 3, 4, 0, 4, 7, 7, 5},
			[]int{3, 7, 5, 6, 3, 5, 5, 7, 6, 6, 6, 4, 6, 6, 6, 7, 6, 5, 6, 6, 6, 6, 6, 5, 5, 5, 6, 3, 6, 3},
		},
		{
			7,
			2,
			2,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{7, 0, 5, 3, 2, 0, 8, 2, 7, 0, 8, 2, 0, 2},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			6,
			5,
			3,
			[]int{0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5},
			[]int{8, 5, 8, 4, 5, 5, 1, 1, 2, 8, 5, 8, 3, 8, 0, 0, 8, 8, 0, 0, 6, 2, 8, 1, 7, 5, 3, 7, 2, 2},
			[]int{5, 5, 5, 0, 0, 5, 0, 5, 0, 5, 5, 5, 5, 5, 5, 5, 5, 5, 0, 5, 0, 5, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			4,
			4,
			4,
			[]int{4, 6, 10, 4, 10, 8, 1, 11, 5, 11, 1, 5, 5, 6, 0, 11},
			[]int{3, 6, 3, 7, 4, 5, 2, 1, 1, 5, 4, 0, 8, 6, 0, 3},
			[]int{4, 6, 6, 6, 5, 8, 8, 8, 7, 7, 2, 9, 7, 7, 9, 9},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{1},
			[]int{0},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{6, 5, 1, 3, 2, 6, 3},
			[]int{0, 1, 1, 0, 1, 1, 0},
		},
	}
	for _, c := range cases {
		for _, n := range []int{-5, 1, 3, 8} {
			f, err := Develop(context.Background(), Raster{c.rows, c.cols, c.data, c.guide}, c.ticks, n, nil)
			if err != nil || !slices.Equal(f.Pixels, c.result) {
				t.Fatalf("wrong %d-lane result after %d steps: %v %v", n, c.ticks, f.Pixels, err)
			}
		}
	}
}
func TestWorkersOverlapAndJoin(t *testing.T) {
	ctx, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	var arrived atomic.Int32
	gate := make(chan struct{})
	sentinel := errors.New("proof reading stopped")
	_, err := Develop(ctx, patterned(6, 4), 2, 3, func(job context.Context, tick, a, b int) error {
		if tick != 0 {
			return errors.New("started another phase after failed sample")
		}
		if arrived.Add(1) == 3 {
			close(gate)
		}
		select {
		case <-gate:
		case <-job.Done():
			return job.Err()
		}
		if a == 0 {
			return sentinel
		}
		<-job.Done()
		return job.Err()
	})
	if !errors.Is(err, sentinel) || arrived.Load() != 3 {
		t.Fatalf("worker lifecycle: arrivals=%d, err=%v", arrived.Load(), err)
	}
}
