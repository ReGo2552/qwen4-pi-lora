package mosaicrun

import (
	"context"
	"sync"
)

func Check(ctx context.Context, ids []int, workers int, check func(context.Context, int) error) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if len(ids) == 0 {
		return nil
	}
	if workers < 1 {
		workers = 1
	}
	if workers > len(ids) {
		workers = len(ids)
	}
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	var wg sync.WaitGroup
	var mu sync.Mutex
	next := 0
	var first error
	take := func() (int, bool) {
		mu.Lock()
		defer mu.Unlock()
		if next == len(ids) || child.Err() != nil {
			return 0, false
		}
		id := ids[next]
		next++
		return id, true
	}
	work := func() {
		defer wg.Done()
		for {
			id, ok := take()
			if !ok {
				return
			}
			if err := check(child, id); err != nil {
				mu.Lock()
				first = err
				cancel()
				mu.Unlock()
				return
			}
		}
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go work()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return err
	}
	return first
}
