package batchcards

import (
	"context"
	"errors"
	"sync"
)

var ErrMissing = errors.New("card absent")

type Ticket struct {
	q     *Queue
	key   string
	state int
	done  chan struct{}
	value string
	err   error
}
type Queue struct {
	mu    sync.Mutex
	order []string
	by    map[string][]*Ticket
}

func New() *Queue { return &Queue{by: map[string][]*Ticket{}} }
func (q *Queue) Add(k string) *Ticket {
	q.mu.Lock()
	defer q.mu.Unlock()
	t := &Ticket{q: q, key: k, done: make(chan struct{})}
	if len(q.by[k]) == 0 {
		q.order = append(q.order, k)
	}
	q.by[k] = append(q.by[k], t)
	return t
}
func (q *Queue) Pending() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.order) }
func (t *Ticket) Cancel() bool {
	q := t.q
	q.mu.Lock()
	defer q.mu.Unlock()
	if t.state != 0 {
		return false
	}
	group := q.by[t.key]
	for i, v := range group {
		if v == t {
			group = append(group[:i], group[i+1:]...)
			break
		}
	}
	if len(group) == 0 {
		delete(q.by, t.key)
		for i, k := range q.order {
			if k == t.key {
				q.order = append(q.order[:i], q.order[i+1:]...)
				q.order = append(q.order, t.key)
				break
			}
		}
	} else {
		q.by[t.key] = group
	}
	t.state = 2
	t.err = context.Canceled
	close(t.done)
	return true
}
func (t *Ticket) Wait(ctx context.Context) (string, error) {
	if e := ctx.Err(); e != nil {
		return "", e
	}
	select {
	case <-t.done:
		return t.value, t.err
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
