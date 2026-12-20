package bucketshutter

import (
	"context"
)

type Log chan<- int

var collectDrops = collectFinalTotal

func Collect(ctx context.Context, drops <-chan int, shutter <-chan struct{}, out Log) error {
	return collectDrops(ctx, drops, shutter, out)
}

// Legacy reports were produced once, at end of day, and omitted zero totals.
func collectFinalTotal(ctx context.Context, drops <-chan int, _ <-chan struct{}, out Log) error {
	total := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case n, ok := <-drops:
			if ok {
				total += n
				continue
			}
			if total == 0 {
				return nil
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case out <- total:
				return nil
			}
		}
	}
}
