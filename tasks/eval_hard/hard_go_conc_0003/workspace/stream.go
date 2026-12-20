package scorefeed

import (
	"context"
	"io"
)

func (f *Feed) Publish(ctx context.Context, text string) (int, error) {
	for {
		f.mu.Lock()
		if e := ctx.Err(); e != nil {
			f.mu.Unlock()
			return 0, e
		}
		if f.closed {
			f.mu.Unlock()
			return 0, ErrClosed
		}
		if len(f.rows) < f.limit {
			f.last++
			id := f.last
			if len(f.readers) > 0 {
				f.rows = append(f.rows, Event{id, text})
			}
			f.signal()
			f.mu.Unlock()
			return id, nil
		}
		w := f.wake
		f.mu.Unlock()
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-w:
		}
	}
}
func (r *Reader) Next(ctx context.Context) (Event, error) {
	f := r.f
	for {
		f.mu.Lock()
		p, ok := f.readers[r]
		if !ok {
			f.mu.Unlock()
			return Event{}, ErrDropped
		}
		if e := ctx.Err(); e != nil {
			f.mu.Unlock()
			return Event{}, e
		}
		if f.closed {
			f.mu.Unlock()
			return Event{}, io.EOF
		}
		if p <= f.last {
			v := f.rows[p-f.rows[0].ID]
			f.readers[r] = p + 1
			f.trim()
			f.signal()
			f.mu.Unlock()
			return v, nil
		}
		w := f.wake
		f.mu.Unlock()
		select {
		case <-ctx.Done():
			return Event{}, ctx.Err()
		case <-w:
		}
	}
}
