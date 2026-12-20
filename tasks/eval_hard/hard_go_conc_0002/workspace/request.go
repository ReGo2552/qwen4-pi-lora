package tilebuild

import "context"

func (r *Registry) Build(ctx context.Context, key string, fn Painter) (string, error) {
	if e := ctx.Err(); e != nil {
		return "", e
	}
	r.mu.Lock()
	x := r.active[key]
	if x == nil {
		var worker context.Context
		worker, cancel := context.WithCancel(ctx)
		x = &run{done: make(chan struct{}), cancel: cancel}
		r.active[key] = x
		go func(this *run) { v, e := fn(worker, key); r.finish(key, this, v, e) }(x)
	}
	x.clients++
	r.mu.Unlock()
	select {
	case <-x.done:
		return x.value, x.err
	case <-ctx.Done():
		r.mu.Lock()
		if r.active[key] == x {
			x.clients--
			if x.clients == 0 {
				x.cancel()
			}
		}
		r.mu.Unlock()
		return "", ctx.Err()
	}
}
