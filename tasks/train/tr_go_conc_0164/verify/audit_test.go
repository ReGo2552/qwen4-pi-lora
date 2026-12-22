package cliffposter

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
			[]int{1, 3, 2, 7},
			[]int{0, 2, 2, 7},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{4, 4, 0, 4, 0, 2, 3, 5, 4, 2, 6, 6, 5, 0, 3, 6, 6, 6, 3, 3, 5},
			[]int{5, 4, 3, 4, 3, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
		},
		{
			7,
			3,
			3,
			[]int{5, 0, 3, 7, 2, 5, 1, 4, 7, 3, 6, 1, 5, 0, 3, 7, 2, 5, 1, 4, 7},
			[]int{5, 1, 6, 0, 1, 3, 0, 0, 8, 2, 8, 1, 4, 5, 4, 6, 4, 8, 1, 6, 6},
			[]int{3, 3, 4, 3, 3, 3, 3, 4, 7, 3, 6, 4, 3, 3, 3, 7, 3, 5, 5, 2, 7},
		},
		{
			5,
			5,
			4,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{2, 6, 2, 4, 1, 3, 7, 7, 8, 5, 5, 1, 5, 5, 2, 2, 3, 4, 1, 0, 1, 8, 6, 3, 4},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			4,
			7,
			1,
			[]int{0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8},
			[]int{8, 4, 7, 1, 6, 7, 8, 6, 6, 3, 0, 4, 3, 0, 1, 3, 3, 4, 5, 7, 0, 7, 6, 5, 1, 2, 3, 0},
			[]int{0, 0, 8, 0, 8, 0, 0, 2, 8, 0, 8, 0, 8, 2, 5, 0, 8, 0, 8, 0, 5, 2, 8, 0, 8, 0, 8, 2},
		},
		{
			6,
			2,
			2,
			[]int{9, 8, 7, 11, 1, 8, 1, 7, 6, 9, 11, 8},
			[]int{2, 1, 5, 5, 5, 5, 1, 1, 7, 6, 4, 7},
			[]int{8, 8, 9, 8, 5, 5, 5, 4, 8, 9, 8, 8},
		},
		{
			3,
			3,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 7, 0},
			[]int{2, 7, 6, 8, 3, 4, 3, 1, 2},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{5, 7, 0, 7, 8, 7, 4, 7, 1, 0, 5, 6, 6, 0, 7, 7},
			[]int{5, 4, 3, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
		},
		{
			5,
			6,
			1,
			[]int{5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4},
			[]int{1, 0, 3, 4, 3, 0, 8, 5, 0, 7, 8, 3, 6, 1, 4, 1, 3, 5, 5, 1, 0, 4, 2, 4, 8, 5, 3, 1, 3, 0},
			[]int{4, 1, 3, 3, 2, 4, 7, 3, 3, 0, 3, 4, 2, 4, 3, 3, 3, 2, 3, 2, 4, 4, 3, 3, 5, 2, 2, 4, 3, 3},
		},
		{
			7,
			2,
			2,
			[]int{5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5},
			[]int{7, 0, 8, 8, 1, 0, 8, 2, 4, 8, 4, 3, 5, 7},
			[]int{5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5},
		},
		{
			6,
			5,
			3,
			[]int{0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8},
			[]int{2, 3, 5, 2, 4, 6, 2, 0, 0, 8, 4, 3, 5, 6, 8, 1, 7, 8, 0, 2, 6, 2, 2, 1, 4, 1, 3, 3, 8, 4},
			[]int{3, 1, 5, 2, 3, 2, 5, 1, 5, 8, 2, 2, 6, 5, 0, 3, 3, 8, 4, 3, 5, 3, 5, 2, 3, 3, 5, 0, 0, 3},
		},
		{
			4,
			4,
			4,
			[]int{8, 4, 10, 4, 5, 0, 8, 0, 6, 10, 2, 3, 5, 2, 8, 0},
			[]int{0, 6, 0, 8, 1, 6, 6, 0, 6, 2, 1, 1, 6, 2, 4, 4},
			[]int{4, 4, 4, 4, 4, 5, 3, 3, 5, 5, 3, 3, 4, 5, 4, 4},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{3},
			[]int{7},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{3, 6, 3, 2, 2, 8, 0},
			[]int{5, 4, 4, 4, 4, 4, 5},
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
