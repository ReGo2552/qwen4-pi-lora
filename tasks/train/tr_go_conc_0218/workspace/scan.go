package shutterquart

import (
	"context"
	"sync"
)

func scatter[T any](parent context.Context, width, n int, work func(context.Context, int) (T, error)) ([]T, error) {
	if e := parent.Err(); e != nil {
		return nil, e
	}
	out := make([]T, n)
	if n == 0 {
		return out, nil
	}
	ctx, stop := context.WithCancelCause(parent)
	defer stop(nil)
	count := min(n, max(1, width))
	jobs := make(chan int)
	var wg sync.WaitGroup
	wg.Add(count)
	for k := 0; k < count; k++ {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case row, ok := <-jobs:
					if !ok {
						return
					}
					value, e := work(ctx, row)
					if e != nil {
						stop(e)
						return
					}
					out[row] = value
				}
			}
		}()
	}
enqueue:
	for k := 0; k < n; k++ {
		select {
		case <-ctx.Done():
			break enqueue
		case jobs <- k:
		}
	}
	close(jobs)
	wg.Wait()
	if e := context.Cause(ctx); e != nil {
		return nil, e
	}
	return out, nil
}
func Inspect(ctx context.Context, q Query, lanes int, probe Probe) (Answer, error) {
	if !q.valid() {
		return Answer{-1, nil}, ErrQuery
	}
	no := Answer{-1, nil}
	rows, e := scatter(ctx, lanes, 64, func(c context.Context, k int) ([4]int, error) {
		var next [4]int
		if probe != nil {
			if err := probe(c, k); err != nil {
				return next, err
			}
		}
		for op := 0; op < 4; op++ {
			to, ok := advance(decode(k), op, q.Dial)
			if ok {
				next[op] = sCode(to)
			} else {
				next[op] = -1
			}
		}
		return next, nil
	})
	if e != nil {
		return no, e
	}
	var g Edges
	copy(g[:], rows)
	return assess(ctx, g, q, lanes)
}
