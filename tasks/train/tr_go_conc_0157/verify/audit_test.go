package clothpleat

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
			[]int{7, 0, 0, 0},
			[]int{5, 4, 2, 3},
			[]int{14, 14, 14, 14},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{3, 2, 1, 3, 4, 4, 7, 2, 5, 4, 8, 1, 5, 8, 1, 7, 3, 3, 7, 6, 5},
			[]int{4, 0, 2, 3, 3, 2, 4, 4, 0, 2, 1, 0, 2, 0, 0, 1, 2, 1, 2, 4, 0},
		},
		{
			7,
			3,
			3,
			[]int{6, 1, 4, 0, 3, 6, 2, 5, 0, 4, 7, 2, 6, 1, 4, 0, 3, 6, 2, 5, 0},
			[]int{1, 7, 7, 7, 2, 0, 4, 1, 8, 0, 5, 1, 2, 1, 6, 8, 7, 4, 8, 4, 4},
			[]int{0, 4, 15, 12, 12, 0, 8, 4, 8, 12, 8, 12, 8, 8, 8, 12, 0, 12, 8, 8, 8},
		},
		{
			5,
			5,
			4,
			[]int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
			[]int{2, 6, 1, 8, 8, 0, 2, 6, 3, 6, 7, 7, 6, 1, 1, 2, 2, 7, 1, 4, 1, 8, 1, 7, 8},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			4,
			7,
			1,
			[]int{0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8},
			[]int{1, 7, 1, 6, 0, 5, 6, 5, 7, 0, 1, 4, 5, 4, 5, 5, 5, 7, 4, 3, 4, 2, 3, 1, 7, 3, 5, 1},
			[]int{0, 0, 0, 15, 15, 0, 15, 0, 0, 15, 0, 15, 0, 15, 0, 0, 0, 0, 15, 0, 15, 15, 0, 0, 0, 0, 0, 0},
		},
		{
			6,
			2,
			2,
			[]int{3, 7, 6, 6, 8, 9, 5, 9, 6, 2, 7, 2},
			[]int{8, 1, 4, 2, 2, 7, 1, 4, 6, 1, 5, 5},
			[]int{12, 4, 8, 1, 9, 13, 13, 14, 11, 5, 4, 15},
		},
		{
			3,
			3,
			3,
			[]int{0, 0, 0, 0, 7, 0, 0, 0, 0},
			[]int{1, 7, 5, 6, 1, 2, 7, 4, 7},
			[]int{0, 15, 0, 15, 0, 15, 0, 15, 0},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{6, 1, 3, 8, 0, 5, 0, 2, 5, 4, 1, 5, 4, 6, 8, 5},
			[]int{0, 2, 6, 1, 1, 4, 0, 8, 2, 2, 2, 1, 5, 8, 2, 6},
		},
		{
			5,
			6,
			1,
			[]int{6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5},
			[]int{2, 3, 5, 4, 3, 2, 5, 8, 6, 0, 7, 2, 3, 3, 3, 3, 2, 2, 3, 4, 4, 3, 3, 7, 1, 6, 4, 5, 0, 6},
			[]int{12, 4, 4, 8, 4, 4, 6, 0, 8, 8, 0, 8, 6, 0, 8, 0, 8, 8, 2, 8, 8, 0, 8, 2, 2, 12, 0, 12, 8, 4},
		},
		{
			7,
			2,
			2,
			[]int{4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4, 4},
			[]int{4, 1, 0, 4, 0, 6, 6, 4, 2, 8, 5, 5, 6, 3},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			6,
			5,
			3,
			[]int{0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8},
			[]int{2, 0, 2, 2, 2, 7, 1, 6, 8, 2, 5, 5, 4, 0, 5, 4, 3, 4, 7, 5, 6, 8, 7, 5, 7, 4, 1, 1, 1, 8},
			[]int{0, 15, 0, 0, 15, 15, 0, 15, 15, 15, 15, 0, 0, 0, 15, 0, 15, 15, 15, 0, 15, 15, 15, 0, 0, 0, 15, 0, 0, 15},
		},
		{
			4,
			4,
			4,
			[]int{3, 3, 9, 9, 8, 7, 4, 11, 7, 2, 10, 4, 0, 2, 8, 7},
			[]int{2, 3, 1, 2, 0, 1, 4, 3, 4, 0, 0, 0, 8, 8, 1, 7},
			[]int{0, 8, 9, 6, 6, 9, 7, 3, 6, 2, 7, 4, 10, 2, 1, 15},
		},
		{
			1,
			1,
			1,
			[]int{7},
			[]int{0},
			[]int{0},
		},
		{
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{3, 0, 3, 3, 7, 2, 3},
			[]int{2, 0, 1, 0, 0, 0, 4},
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
