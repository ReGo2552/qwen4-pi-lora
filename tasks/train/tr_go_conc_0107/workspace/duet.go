package cuecounterpoint

import "context"

// Duet drains separate performer channels until no future pair is possible.
func Duet(ctx context.Context, left, right <-chan int, out chan<- int) error {
	var l, r []int
	for {
		if left == nil || right == nil {
			return nil
		}
		if len(l) > 0 && len(r) > 0 {
			select {
			case out <- r[0] - l[0]:
				l = l[1:]
				r = r[1:]
			case <-ctx.Done():
				return ctx.Err()
			}
			continue
		}
		select {
		case x, ok := <-left:
			if !ok {
				left = nil
			} else {
				l = append(l, x)
			}
		case x, ok := <-right:
			if !ok {
				right = nil
			} else {
				r = append(r, x)
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
