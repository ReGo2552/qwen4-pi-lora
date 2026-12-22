package glosschess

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
			[]int{3, 4, 0, 2},
			[]int{7, 0, 0, 0},
		},
		{
			3,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{2, 4, 2, 1, 4, 4, 8, 8, 1, 4, 6, 5, 0, 5, 7, 5, 1, 8, 4, 0, 4},
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
		},
		{
			7,
			3,
			3,
			[]int{6, 1, 4, 0, 3, 6, 2, 5, 0, 4, 7, 2, 6, 1, 4, 0, 3, 6, 2, 5, 0},
			[]int{6, 0, 4, 7, 7, 8, 4, 3, 2, 7, 7, 6, 2, 1, 7, 0, 0, 5, 4, 8, 4},
			[]int{6, 4, 4, 2, 4, 6, 2, 5, 0, 4, 5, 2, 6, 3, 4, 0, 3, 4, 2, 2, 0},
		},
		{
			5,
			5,
			4,
			[]int{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
			[]int{7, 6, 2, 8, 5, 4, 6, 2, 4, 4, 3, 8, 8, 4, 0, 5, 2, 0, 5, 5, 7, 5, 8, 5, 3},
			[]int{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3},
		},
		{
			4,
			7,
			1,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2},
			[]int{3, 5, 6, 0, 6, 2, 8, 3, 5, 1, 3, 5, 7, 7, 2, 8, 1, 6, 5, 1, 4, 0, 4, 7, 8, 2, 7, 0},
			[]int{0, 2, 2, 2, 2, 2, 0, 2, 2, 2, 2, 2, 2, 2, 0, 2, 2, 2, 2, 2, 0, 2, 2, 2, 2, 2, 0, 2},
		},
		{
			6,
			2,
			2,
			[]int{10, 10, 4, 4, 7, 1, 3, 0, 0, 8, 6, 10},
			[]int{4, 2, 2, 1, 8, 7, 2, 8, 0, 1, 5, 4},
			[]int{10, 10, 4, 4, 7, 1, 3, 0, 0, 8, 6, 10},
		},
		{
			3,
			3,
			3,
			[]int{7, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{7, 4, 1, 5, 5, 1, 0, 4, 8},
			[]int{7, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			2,
			8,
			4,
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
			[]int{4, 2, 1, 2, 1, 0, 6, 6, 0, 5, 6, 1, 8, 0, 2, 1},
			[]int{5, 4, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 3, 4},
		},
		{
			5,
			6,
			1,
			[]int{6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5, 0, 3, 6, 1, 4, 7, 2, 5},
			[]int{1, 5, 4, 2, 5, 4, 6, 2, 4, 2, 3, 5, 1, 5, 6, 7, 6, 1, 0, 5, 5, 6, 6, 1, 5, 7, 5, 3, 8, 0},
			[]int{6, 1, 4, 7, 2, 5, 0, 3, 6, 4, 4, 5, 2, 5, 3, 3, 3, 1, 4, 5, 2, 2, 0, 3, 6, 1, 4, 7, 5, 5},
		},
		{
			7,
			2,
			2,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{5, 5, 5, 2, 1, 5, 8, 6, 2, 3, 8, 5, 0, 0},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			6,
			5,
			3,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2},
			[]int{7, 1, 3, 4, 1, 2, 1, 8, 5, 7, 0, 5, 0, 8, 4, 3, 2, 5, 5, 8, 2, 0, 5, 1, 5, 7, 2, 7, 1, 8},
			[]int{0, 2, 0, 0, 0, 2, 2, 2, 2, 0, 0, 2, 2, 2, 0, 0, 2, 2, 2, 2, 0, 2, 2, 2, 2, 2, 2, 2, 0, 2},
		},
		{
			4,
			4,
			4,
			[]int{10, 6, 8, 6, 1, 9, 6, 7, 4, 11, 11, 11, 6, 0, 1, 2},
			[]int{5, 0, 2, 5, 7, 7, 3, 3, 8, 6, 5, 2, 6, 1, 2, 8},
			[]int{10, 6, 6, 6, 4, 6, 6, 7, 4, 6, 6, 11, 6, 0, 1, 2},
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
			[]int{2, 6, 8, 3, 0, 7, 3},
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
