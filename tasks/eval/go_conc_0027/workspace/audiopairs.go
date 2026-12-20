package audiopairs

import (
	"context"
)

type Pair struct{ Left, Right int }

func Zip(ctx context.Context, left, right <-chan int) <-chan Pair {
	out := make(chan Pair)
	go func() {
		defer close(out)
		for {
			var p Pair
			var haveL, haveR bool
			l, r := left, right
			for !haveL || !haveR {
				if !haveL {
					r = nil
				} else if !haveR {
					r = right
				}
				select {
				case <-ctx.Done():
					return
				case x, ok := <-l:
					if !ok {
						return
					}
					p.Left = x
					haveL = true
					l = nil
				case x, ok := <-r:
					if !ok {
						return
					}
					p.Right = x
					haveR = true
					r = nil
				}
			}
			select {
			case <-ctx.Done():
				return
			case out <- p:
			}
		}
	}()
	return out
}
