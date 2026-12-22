package tracedust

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
			[]int{4, 4, 5, 4},
			[]int{1, 1, 1, 1},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{1, 3, 1, 3, 0, 7, 0, 6, 4, 7, 2, 4, 7, 6, 8, 8, 2, 3, 8, 4, 7},
			[]int{0, 1, 0, 1, 0, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			7,
			3,
			3,
			[]int{4, 7, 2, 6, 1, 4, 0, 3, 6, 2, 5, 0, 4, 7, 2, 6, 1, 4, 0, 3, 6},
			[]int{1, 4, 4, 7, 2, 6, 5, 5, 5, 6, 0, 3, 2, 7, 3, 0, 2, 8, 4, 8, 6},
			[]int{0, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1},
		},
		{
			5,
			5,
			4,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{8, 4, 2, 3, 8, 3, 3, 5, 3, 2, 6, 5, 8, 1, 8, 8, 6, 6, 8, 1, 5, 0, 3, 7, 3},
			[]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 0, 1, 0, 1, 1, 1},
		},
		{
			4,
			7,
			1,
			[]int{0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7},
			[]int{7, 2, 1, 6, 3, 5, 4, 2, 4, 1, 2, 1, 3, 4, 5, 7, 4, 0, 2, 6, 1, 2, 7, 8, 8, 1, 1, 0},
			[]int{1, 1, 0, 1, 1, 1, 1, 1, 1, 0, 1, 0, 1, 1, 1, 1, 1, 0, 1, 1, 0, 1, 1, 1, 1, 0, 0, 0},
		},
		{
			6,
			2,
			2,
			[]int{11, 7, 8, 2, 9, 11, 0, 4, 9, 0, 0, 7},
			[]int{0, 7, 2, 6, 4, 2, 8, 6, 0, 0, 3, 0},
			[]int{0, 1, 1, 1, 1, 1, 1, 1, 0, 0, 1, 0},
		},
		{
			3,
			3,
			3,
			[]int{0, 0, 0, 0, 0, 0, 7, 0, 0},
			[]int{3, 7, 4, 5, 5, 7, 0, 5, 2},
			[]int{1, 1, 1, 1, 1, 1, 0, 1, 1},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{3, 4, 8, 0, 1, 3, 8, 7, 6, 6, 0, 7, 2, 8, 5, 1},
			[]int{1, 1, 1, 0, 0, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 0},
		},
		{
			5,
			6,
			1,
			[]int{4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3},
			[]int{7, 7, 6, 5, 7, 0, 2, 4, 8, 4, 7, 5, 0, 4, 6, 2, 0, 4, 5, 2, 7, 0, 1, 2, 5, 6, 8, 4, 3, 3},
			[]int{1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 0, 1, 1, 1, 1, 0, 0, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			7,
			2,
			2,
			[]int{2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2, 2},
			[]int{2, 3, 0, 2, 4, 2, 7, 1, 6, 5, 3, 8, 6, 8},
			[]int{1, 1, 0, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1},
		},
		{
			6,
			5,
			3,
			[]int{0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7},
			[]int{3, 5, 0, 4, 5, 3, 0, 4, 8, 6, 2, 7, 4, 4, 0, 7, 8, 0, 1, 7, 0, 6, 7, 7, 5, 0, 7, 4, 1, 2},
			[]int{1, 1, 0, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 0, 0, 1, 0, 1, 1, 1, 1, 0, 1, 1, 0, 1},
		},
		{
			4,
			4,
			4,
			[]int{4, 5, 11, 7, 4, 2, 5, 5, 11, 8, 4, 5, 10, 7, 7, 8},
			[]int{8, 3, 8, 8, 8, 6, 0, 2, 4, 0, 6, 5, 6, 4, 4, 8},
			[]int{1, 1, 1, 1, 1, 1, 0, 1, 1, 0, 1, 1, 1, 1, 1, 1},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{2},
			[]int{1},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{0, 4, 7, 3, 2, 4, 3},
			[]int{0, 1, 1, 1, 1, 1, 1},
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
