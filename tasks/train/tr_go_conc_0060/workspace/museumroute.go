package museumroute

import (
	"context"
)

func Transfer(ctx context.Context, in <-chan Stop, out chan<- Stop) error {
	for {
		select {
		case <-ctx.Done():
			return context.Cause(ctx)
		case s, ok := <-in:
			if !ok {
				return nil
			}
			select {
			case out <- s:
			case <-ctx.Done():
				return ctx.Err()
			}
		}
	}
}
