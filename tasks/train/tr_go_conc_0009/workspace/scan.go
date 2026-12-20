package switchrail

import (
	"context"
	"sync"
)

type span struct{ begin, end int }

// partition uses contiguous input ranges so a front end may trace each worker.
func partition(length, workers int) []span {
	if length == 0 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > length {
		workers = length
	}
	q, r := length/workers, length%workers
	out := make([]span, workers)
	start := 0
	for i := range out {
		size := q
		if i < r {
			size++
		}
		out[i] = span{start, start + size}
		start += size
	}
	return out
}
func reduce(ctx context.Context, data []int) (Summary, error) {
	s := Empty()
	for _, v := range data {
		if err := ctx.Err(); err != nil {
			return Empty(), err
		}
		s = Join(s, Sample(v))
	}
	return s, nil
}

// Scan preserves the input ordering even when a later worker completes first.
// Observe, when non-nil, is called from each worker with its starting offset.
func Scan(ctx context.Context, data []int, workers int, observe func(int)) (Summary, error) {
	if err := ctx.Err(); err != nil {
		return Empty(), err
	}
	ranges := partition(len(data), workers)
	parts := make([]Summary, len(ranges))
	var wg sync.WaitGroup
	for i, r := range ranges {
		wg.Add(1)
		go func(index int, r span) {
			defer wg.Done()
			if observe != nil {
				observe(r.begin)
			}
			part, err := reduce(ctx, data[r.begin:r.end])
			if err == nil {
				parts[index] = part
			}
		}(i, r)
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return Empty(), err
	}
	acc := Empty()
	for _, part := range parts {
		acc = Join(acc, part)
	}
	return acc, nil
}
