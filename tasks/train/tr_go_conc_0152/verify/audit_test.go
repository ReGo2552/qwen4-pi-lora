package wirepulse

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
			[]int{4, 2, 4, 3},
			[]int{0, 0, 0, 0},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{5, 2, 5, 7, 8, 7, 0, 4, 7, 6, 4, 4, 1, 0, 5, 8, 8, 2, 4, 7, 0},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 0, 0, 1, 1, 1, 1, 1, 0},
		},
		{
			7,
			3,
			3,
			[]int{1, 4, 7, 3, 6, 1, 5, 0, 3, 7, 2, 5, 1, 4, 7, 3, 6, 1, 5, 0, 3},
			[]int{8, 7, 7, 5, 7, 1, 2, 5, 2, 4, 5, 4, 0, 4, 7, 2, 7, 8, 1, 7, 1},
			[]int{1, 0, 0, 1, 0, 1, 0, 0, 1, 0, 1, 0, 1, 0, 0, 3, 0, 1, 0, 0, 1},
		},
		{
			5,
			5,
			4,
			[]int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2},
			[]int{3, 4, 3, 7, 5, 0, 1, 1, 7, 2, 7, 1, 5, 1, 7, 1, 0, 0, 3, 3, 7, 6, 1, 6, 0},
			[]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			4,
			7,
			1,
			[]int{0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3},
			[]int{3, 3, 8, 4, 4, 4, 8, 7, 3, 2, 3, 2, 3, 1, 6, 0, 5, 5, 3, 5, 1, 4, 8, 7, 4, 0, 0, 0},
			[]int{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1},
		},
		{
			6,
			2,
			2,
			[]int{5, 2, 7, 8, 7, 9, 2, 2, 6, 5, 0, 10},
			[]int{8, 3, 6, 3, 7, 7, 8, 6, 3, 7, 3, 1},
			[]int{0, 1, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0},
		},
		{
			3,
			3,
			3,
			[]int{0, 0, 0, 0, 0, 0, 7, 0, 0},
			[]int{6, 7, 3, 0, 1, 2, 8, 4, 1},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{3, 5, 0, 0, 4, 3, 1, 0, 7, 1, 0, 6, 2, 1, 6, 5},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 1, 0},
		},
		{
			5,
			6,
			1,
			[]int{1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0},
			[]int{6, 1, 6, 8, 2, 6, 6, 5, 6, 6, 4, 6, 8, 7, 2, 8, 2, 4, 3, 8, 2, 0, 3, 3, 3, 6, 0, 1, 8, 2},
			[]int{1, 0, 0, 3, 0, 0, 1, 0, 2, 0, 0, 3, 0, 0, 1, 0, 2, 0, 0, 3, 0, 0, 1, 0, 2, 0, 0, 3, 0, 0},
		},
		{
			7,
			2,
			2,
			[]int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2},
			[]int{5, 6, 5, 7, 3, 5, 7, 8, 0, 1, 5, 5, 1, 6},
			[]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			6,
			5,
			3,
			[]int{0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3},
			[]int{4, 0, 1, 7, 5, 0, 2, 6, 3, 2, 7, 3, 3, 3, 4, 1, 7, 4, 3, 4, 7, 8, 3, 7, 2, 7, 5, 5, 5, 4},
			[]int{0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1, 0, 1},
		},
		{
			4,
			4,
			4,
			[]int{3, 11, 4, 10, 7, 10, 6, 6, 3, 11, 10, 1, 1, 3, 9, 2},
			[]int{7, 0, 1, 2, 2, 2, 3, 5, 2, 3, 8, 6, 8, 1, 8, 1},
			[]int{1, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1, 1, 1, 0, 1},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{8},
			[]int{0},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{4, 0, 2, 1, 8, 2, 6},
			[]int{0, 0, 0, 0, 0, 0, 0},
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
