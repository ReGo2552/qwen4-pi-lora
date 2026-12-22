package waxguard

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
			[]int{0, 0, 7, 0},
			[]int{1, 2, 6, 0},
			[]int{0, 0, 7, 0},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{7, 5, 2, 2, 4, 3, 0, 8, 2, 2, 3, 8, 5, 4, 2, 0, 6, 5, 4, 2, 5},
			[]int{3, 3, 3, 3, 3, 3, 5, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
		},
		{
			7,
			3,
			3,
			[]int{4, 7, 2, 6, 1, 4, 0, 3, 6, 2, 5, 0, 4, 7, 2, 6, 1, 4, 0, 3, 6},
			[]int{2, 8, 8, 3, 7, 3, 5, 5, 0, 4, 5, 2, 5, 6, 4, 2, 6, 4, 1, 7, 3},
			[]int{4, 3, 3, 3, 3, 3, 3, 3, 6, 2, 2, 2, 3, 2, 2, 3, 3, 2, 0, 2, 2},
		},
		{
			5,
			5,
			4,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{4, 3, 7, 1, 4, 2, 1, 4, 3, 4, 0, 5, 4, 1, 6, 5, 7, 5, 2, 0, 6, 6, 1, 7, 5},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			4,
			7,
			1,
			[]int{0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6},
			[]int{0, 4, 4, 3, 5, 3, 4, 1, 3, 3, 1, 4, 0, 8, 1, 1, 3, 3, 4, 8, 2, 3, 3, 0, 3, 3, 2, 2},
			[]int{0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 1, 0, 6, 0, 6, 0, 1, 0, 6, 0, 6, 0, 6, 0, 6},
		},
		{
			6,
			2,
			2,
			[]int{3, 6, 6, 9, 1, 2, 6, 8, 11, 7, 10, 3},
			[]int{6, 1, 3, 0, 5, 4, 5, 1, 8, 5, 7, 0},
			[]int{5, 5, 6, 9, 3, 2, 6, 6, 7, 6, 5, 3},
		},
		{
			3,
			3,
			3,
			[]int{7, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{3, 0, 2, 4, 7, 8, 0, 8, 3},
			[]int{7, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{0, 1, 1, 8, 2, 8, 1, 4, 8, 5, 3, 4, 5, 8, 4, 6},
			[]int{5, 3, 3, 3, 3, 3, 3, 3, 4, 3, 3, 3, 3, 3, 3, 3},
		},
		{
			5,
			6,
			1,
			[]int{4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3},
			[]int{8, 5, 2, 0, 7, 0, 2, 5, 5, 6, 7, 3, 4, 6, 0, 0, 0, 8, 3, 8, 8, 7, 3, 4, 0, 0, 1, 0, 1, 7},
			[]int{6, 4, 3, 5, 2, 3, 5, 3, 4, 3, 3, 3, 2, 3, 6, 1, 4, 4, 3, 3, 3, 3, 4, 2, 4, 7, 2, 5, 0, 1},
		},
		{
			7,
			2,
			2,
			[]int{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
			[]int{5, 2, 6, 7, 2, 0, 7, 2, 4, 1, 1, 2, 7, 2},
			[]int{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
		},
		{
			6,
			5,
			3,
			[]int{0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6},
			[]int{4, 4, 3, 3, 3, 7, 2, 6, 4, 0, 3, 4, 7, 4, 2, 7, 2, 0, 0, 0, 2, 5, 7, 4, 0, 3, 5, 3, 3, 2},
			[]int{0, 6, 0, 6, 0, 0, 0, 1, 0, 6, 0, 4, 4, 4, 0, 0, 0, 6, 0, 6, 0, 2, 5, 5, 0, 6, 3, 4, 0, 6},
		},
		{
			4,
			4,
			4,
			[]int{9, 10, 11, 7, 8, 10, 2, 2, 1, 5, 4, 10, 4, 5, 2, 2},
			[]int{1, 2, 8, 7, 4, 8, 2, 8, 0, 3, 7, 2, 4, 0, 2, 6},
			[]int{8, 8, 5, 4, 6, 6, 4, 5, 1, 4, 5, 10, 3, 5, 3, 2},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{0},
			[]int{7},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{8, 5, 8, 6, 1, 1, 6},
			[]int{4, 4, 4, 4, 4, 4, 4},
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
