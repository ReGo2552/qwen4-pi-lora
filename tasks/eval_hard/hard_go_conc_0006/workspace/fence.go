package flushmark

import "context"

func (l *Ledger) Wait(ctx context.Context, mark int) error {
	for {
		l.mu.Lock()
		if mark < 0 || mark > l.issued {
			l.mu.Unlock()
			return ErrUnknown
		}
		if err := ctx.Err(); err != nil {
			l.mu.Unlock()
			return err
		}
		if l.front >= l.issued {
			var out error
			if l.badAt > 0 {
				out = l.bad
			}
			l.mu.Unlock()
			return out
		}
		w := l.changed
		l.mu.Unlock()
		select {
		case <-w:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}
