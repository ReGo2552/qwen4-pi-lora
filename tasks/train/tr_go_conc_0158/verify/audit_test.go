package frostplate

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
			[]int{0, 7, 0, 0},
			[]int{2, 7, 2, 0},
			[]int{0, 7, 0, 0},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{7, 5, 8, 7, 0, 4, 6, 2, 0, 1, 0, 3, 1, 8, 5, 5, 0, 1, 2, 5, 8},
			[]int{5, 4, 0, 4, 0, 0, 5, 0, 0, 0, 0, 0, 0, 4, 4, 0, 0, 0, 0, 0, 4},
		},
		{
			7,
			3,
			3,
			[]int{7, 2, 5, 1, 4, 7, 3, 6, 1, 5, 0, 3, 7, 2, 5, 1, 4, 7, 3, 6, 1},
			[]int{6, 6, 5, 2, 2, 3, 6, 0, 6, 5, 4, 2, 4, 0, 2, 5, 4, 2, 2, 1, 8},
			[]int{7, 0, 5, 0, 0, 7, 0, 6, 0, 5, 0, 0, 7, 0, 0, 0, 0, 7, 3, 6, 0},
		},
		{
			5,
			5,
			4,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{5, 3, 3, 8, 4, 0, 6, 8, 2, 6, 7, 5, 6, 7, 3, 3, 3, 6, 7, 2, 5, 7, 1, 1, 2},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			4,
			7,
			1,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2},
			[]int{6, 8, 7, 4, 2, 0, 8, 6, 0, 2, 2, 4, 4, 4, 3, 5, 8, 5, 2, 6, 1, 6, 3, 4, 1, 6, 8, 0},
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 0, 0, 0, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2},
		},
		{
			6,
			2,
			2,
			[]int{0, 8, 3, 0, 9, 10, 5, 0, 10, 9, 3, 10},
			[]int{2, 2, 8, 0, 1, 4, 5, 7, 5, 2, 3, 5},
			[]int{0, 8, 3, 0, 9, 10, 0, 0, 10, 0, 0, 0},
		},
		{
			3,
			3,
			3,
			[]int{7, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{2, 0, 6, 7, 1, 5, 4, 7, 7},
			[]int{7, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{4, 0, 1, 3, 4, 1, 2, 8, 2, 7, 1, 6, 0, 6, 6, 2},
			[]int{5, 0, 4, 4, 0, 4, 4, 5, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			5,
			6,
			1,
			[]int{7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6},
			[]int{8, 3, 7, 5, 5, 4, 8, 6, 8, 6, 3, 3, 3, 6, 3, 1, 7, 8, 2, 7, 5, 8, 0, 8, 1, 6, 5, 4, 7, 3},
			[]int{7, 2, 5, 0, 3, 6, 0, 0, 7, 0, 0, 0, 0, 6, 0, 0, 7, 0, 0, 0, 0, 6, 0, 4, 7, 2, 5, 0, 0, 6},
		},
		{
			7,
			2,
			2,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{1, 0, 3, 7, 4, 3, 3, 4, 2, 4, 3, 3, 0, 6},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			6,
			5,
			3,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2},
			[]int{2, 0, 2, 1, 7, 7, 6, 7, 8, 5, 1, 1, 0, 4, 1, 1, 2, 2, 1, 0, 6, 6, 2, 4, 6, 8, 5, 4, 1, 0},
			[]int{0, 2, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2},
		},
		{
			4,
			4,
			4,
			[]int{11, 5, 3, 7, 7, 11, 2, 3, 7, 7, 0, 5, 7, 4, 6, 1},
			[]int{8, 7, 6, 5, 4, 7, 0, 7, 3, 5, 8, 0, 3, 1, 3, 1},
			[]int{11, 0, 3, 7, 0, 11, 0, 3, 0, 0, 0, 5, 0, 0, 6, 1},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{1},
			[]int{7},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{5, 5, 5, 4, 8, 5, 8},
			[]int{5, 4, 4, 0, 0, 4, 5},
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
