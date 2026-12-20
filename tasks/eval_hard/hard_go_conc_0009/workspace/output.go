package sheetpipe

import "context"

func Run(ctx context.Context, n, width int, render Render, emit Emit) error {
	if n <= 0 {
		return nil
	}
	if e := ctx.Err(); e != nil {
		return e
	}
	width = max(1, width)
	wc, off := context.WithCancel(ctx)
	s := stage{ctx: wc, done: make(chan result), fn: render}
	defer func() { off() }()
	next, front := 0, 0
	pending := map[int]result{}
	for front < n {
		for next < n && next-front-len(pending) < width {
			s.start(next)
			next++
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case r := <-s.done:
			if r.err != nil {
				return r.err
			}
			pending[r.id] = r
		}
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			r, ok := pending[front]
			if !ok {
				break
			}
			if r.err != nil {
				return r.err
			}
			if err := emit(front, r.text); err != nil {
				return err
			}
			delete(pending, front)
			front++
		}
	}
	return nil
}
