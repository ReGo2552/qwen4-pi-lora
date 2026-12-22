package hexcrystal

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
			[]int{7, 6, 1, 4},
			[]int{0, 1, 1, 0},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{7, 8, 8, 7, 7, 1, 8, 2, 1, 5, 8, 6, 4, 4, 1, 8, 2, 7, 3, 0, 5},
			[]int{1, 0, 0, 1, 1, 1, 1, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 1, 1, 0, 1},
		},
		{
			7,
			3,
			3,
			[]int{5, 0, 3, 7, 2, 5, 1, 4, 7, 3, 6, 1, 5, 0, 3, 7, 2, 5, 1, 4, 7},
			[]int{6, 8, 3, 7, 8, 3, 4, 8, 1, 4, 0, 2, 4, 4, 1, 1, 3, 2, 6, 7, 2},
			[]int{0, 0, 0, 1, 0, 1, 1, 0, 1, 0, 0, 0, 1, 0, 0, 1, 0, 0, 1, 1, 1},
		},
		{
			5,
			5,
			4,
			[]int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2},
			[]int{5, 2, 3, 1, 6, 5, 5, 5, 7, 2, 0, 3, 6, 3, 2, 4, 8, 3, 6, 8, 3, 3, 7, 6, 7},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			4,
			7,
			1,
			[]int{0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7},
			[]int{8, 5, 3, 2, 6, 1, 3, 8, 8, 3, 1, 8, 7, 8, 7, 8, 1, 4, 6, 8, 1, 3, 4, 1, 8, 8, 1, 1},
			[]int{0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 1, 0, 1},
		},
		{
			6,
			2,
			2,
			[]int{5, 1, 4, 4, 3, 6, 9, 0, 2, 2, 10, 3},
			[]int{5, 5, 3, 4, 0, 2, 4, 5, 2, 7, 5, 1},
			[]int{0, 0, 0, 1, 1, 0, 0, 0, 0, 1, 1, 1},
		},
		{
			3,
			3,
			3,
			[]int{0, 0, 0, 7, 0, 0, 0, 0, 0},
			[]int{8, 3, 6, 0, 2, 3, 5, 4, 1},
			[]int{0, 1, 0, 1, 1, 0, 0, 0, 1},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{0, 1, 8, 1, 8, 1, 0, 0, 4, 1, 0, 3, 4, 3, 5, 8},
			[]int{1, 1, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0},
		},
		{
			5,
			6,
			1,
			[]int{5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4},
			[]int{5, 1, 8, 5, 6, 1, 6, 8, 7, 7, 2, 6, 2, 0, 0, 2, 0, 1, 7, 2, 0, 6, 8, 3, 2, 0, 2, 2, 8, 6},
			[]int{1, 0, 1, 0, 1, 0, 0, 1, 0, 0, 0, 1, 0, 1, 0, 1, 0, 0, 0, 1, 0, 1, 0, 0, 1, 0, 1, 0, 1, 0},
		},
		{
			7,
			2,
			2,
			[]int{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
			[]int{1, 8, 7, 0, 3, 8, 8, 1, 5, 5, 4, 8, 3, 5},
			[]int{1, 0, 1, 0, 0, 1, 0, 1, 1, 1, 1, 1, 0, 0},
		},
		{
			6,
			5,
			3,
			[]int{0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7},
			[]int{6, 0, 1, 6, 4, 8, 8, 3, 7, 4, 5, 8, 0, 0, 5, 6, 4, 3, 6, 4, 2, 0, 6, 8, 5, 8, 1, 2, 8, 1},
			[]int{1, 0, 0, 1, 1, 0, 1, 0, 1, 0, 1, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1},
		},
		{
			4,
			4,
			4,
			[]int{9, 5, 1, 4, 10, 2, 10, 9, 6, 5, 0, 4, 6, 2, 1, 11},
			[]int{5, 0, 5, 5, 8, 1, 7, 5, 3, 1, 6, 3, 1, 5, 8, 7},
			[]int{1, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 1, 0, 1, 1, 0},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{7},
			[]int{0},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{5, 4, 0, 3, 2, 7, 1},
			[]int{0, 1, 1, 0, 0, 0, 1},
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
