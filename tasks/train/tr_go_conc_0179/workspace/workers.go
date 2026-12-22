package cardaperture

import (
	"context"
	"sync"
)

type Observer func(context.Context, int) error

func visit(ctx context.Context, h Observer, id int) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	if h != nil {
		return h(ctx, id)
	}
	return nil
}

// parallel owns the queue and channel lifetime. No tasks are admitted after a
// worker cancels its group; every admitted worker is joined before returning.
func parallel(parent context.Context, lanes, jobs int, f func(context.Context, int) error) error {
	if e := parent.Err(); e != nil {
		return e
	}
	if jobs == 0 {
		return nil
	}
	ctx, stop := context.WithCancelCause(parent)
	defer stop(nil)
	count := min(jobs, max(1, lanes))
	q := make(chan int)
	var wg sync.WaitGroup
	for k := 0; k < count; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case id, ok := <-q:
					if !ok {
						return
					}
					if e := f(ctx, id); e != nil {
						stop(e)
						return
					}
				}
			}
		}()
	}
feed:
	for id := 0; id < jobs; id++ {
		select {
		case q <- id:
		case <-ctx.Done():
			break feed
		}
	}
	close(q)
	wg.Wait()
	return context.Cause(ctx)
}
