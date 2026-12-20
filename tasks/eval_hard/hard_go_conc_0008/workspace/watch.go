package cueboard

import (
	"context"
	"errors"
)

var ErrStopped = errors.New("watch stopped")

func (w *Watch) Stop() {
	b := w.b
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.live[w]; ok {
		delete(b.live, w)
		w.stopped = true
		close(w.done)
	}
}
func (w *Watch) Wait(ctx context.Context) (int, error) {
	if e := ctx.Err(); e != nil {
		return 0, e
	}
	select {
	case <-w.done:
		if w.stopped {
			return 0, ErrStopped
		}
		return w.at, nil
	case <-ctx.Done():
		w.Stop()
		return 0, ctx.Err()
	}
}
