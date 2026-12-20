package batchcards

import "context"

type Lookup func(context.Context, []string) (map[string]string, error)

func (q *Queue) Flush(ctx context.Context, limit int, lookup Lookup) (int, error) {
	if e := ctx.Err(); e != nil {
		return 0, e
	}
	q.mu.Lock()
	n := min(len(q.order), max(0, limit))
	keys := append([]string(nil), q.order[:n]...)
	if len(keys) > 1 {
		keys[0], keys[1] = keys[1], keys[0]
	}
	q.order = q.order[n:]
	groups := map[string][]*Ticket{}
	for _, k := range keys {
		groups[k] = q.by[k]
		delete(q.by, k)
		for _, t := range groups[k] {
			t.state = 1
		}
	}
	q.mu.Unlock()
	if n == 0 {
		return 0, nil
	}
	values, e := lookup(ctx, keys)
	q.mu.Lock()
	defer q.mu.Unlock()
	for k, g := range groups {
		v, ok := values[k]
		for _, t := range g {
			t.value = v
			t.err = e
			if !ok {
				t.err = ErrMissing
			}
			t.state = 2
			close(t.done)
		}
	}
	return n, e
}
