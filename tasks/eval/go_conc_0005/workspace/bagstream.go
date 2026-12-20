package bagstream

import (
	"context"
)

func Bags(ctx context.Context, input <-chan string, size int) <-chan []string {
	if size < 1 {
		size = 1
	}
	out := make(chan []string)
	go func() {
		defer close(out)
		pending := make([]string, 0, size)
		emit := func() bool {
			if len(pending) == 0 {
				return true
			}
			delivery := append([]string(nil), pending...)
			select {
			case out <- delivery:
				pending = pending[:0]
				return true
			case <-ctx.Done():
				return false
			}
		}
		for {
			select {
			case <-ctx.Done():
				return
			case s, ok := <-input:
				if !ok {
					return
				}
				pending = append(pending, s)
				if len(pending) == size && !emit() {
					return
				}
			}
		}
	}()
	return out
}
