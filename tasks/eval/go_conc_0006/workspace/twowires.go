package twowires

import (
	"context"
)

type Event struct {
	Station string
	Serial  int
}

func Merge(ctx context.Context, left, right <-chan Event) <-chan Event {
	out := make(chan Event)
	go func() {
		defer close(out)
		for left != nil || right != nil {
			if left == nil {
				return
			}
			var e Event
			var ok bool
			select {
			case <-ctx.Done():
				return
			case e, ok = <-left:
				if !ok {
					left = nil
					continue
				}
			case e, ok = <-right:
				if !ok {
					right = nil
					continue
				}
			}
			select {
			case <-ctx.Done():
				return
			case out <- e:
			}
		}
	}()
	return out
}
