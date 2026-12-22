package clothpleat

import (
	"context"
	"sync"
)

type Reader func(context.Context, Raster) error

func ReadContact(ctx context.Context, plate Raster, readers []Reader) error {
	final, e := Develop(ctx, plate, 1, 2, nil)
	if e != nil {
		return e
	}
	results := make([]error, len(readers))
	var wg sync.WaitGroup
	for i, inspect := range readers {
		if inspect == nil {
			continue
		}
		wg.Add(1)
		go func(k int, f Reader) { defer wg.Done(); results[k] = f(ctx, final.cloned()) }(i, inspect)
	}
	wg.Wait()
	for i := len(results) - 1; i >= 0; i-- {
		if results[i] != nil {
			return results[i]
		}
	}
	return ctx.Err()
}
