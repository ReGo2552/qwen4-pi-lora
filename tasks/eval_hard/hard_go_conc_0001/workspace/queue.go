package pressroom

import "context"

func (r *Room) pump() {
	for len(r.queue) > 0 {
		i := 0
		for i+1 < len(r.queue) && r.queue[i].weight > r.limit-r.used {
			i++
		}
		q := r.queue[i]
		if q.weight > r.limit-r.used {
			return
		}
		r.queue = append(r.queue[:i], r.queue[i+1:]...)
		r.used += q.weight
		q.granted = true
		close(q.ready)
	}
}
func (r *Room) Acquire(ctx context.Context, units int) (*Permit, error) {
	if units <= 0 {
		return nil, ErrWeight
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	q := &request{weight: units, ready: make(chan struct{})}
	r.mu.Lock()
	r.queue = append(r.queue, q)
	r.pump()
	r.mu.Unlock()
	select {
	case <-q.ready:
		return &Permit{r: r, weight: units}, nil
	case <-ctx.Done():
		r.mu.Lock()
		defer r.mu.Unlock()
		if q.granted {
			return &Permit{r: r, weight: units}, nil
		}
		for i, item := range r.queue {
			if item == q {
				r.queue = append(r.queue[:i], r.queue[i+1:]...)
				break
			}
		}
		return nil, ctx.Err()
	}
}
