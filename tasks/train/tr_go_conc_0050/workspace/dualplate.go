package dualplate

import (
	"context"
)

func Split(ctx context.Context, in <-chan Negative, tags chan<- int, film chan<- byte) error {
	for {
		var x Negative
		var ok bool
		select {
		case <-ctx.Done():
			return ctx.Err()
		case x, ok = <-in:
			if !ok {
				return nil
			}
		}
		select {
		case tags <- x.Tag:
		case <-ctx.Done():
			return ctx.Err()
		}
		film <- x.Ink
	}
}
