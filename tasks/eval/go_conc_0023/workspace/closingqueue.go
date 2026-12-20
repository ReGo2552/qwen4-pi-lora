package closingqueue

import (
	"context"
	"io"
	"sync"
)

type Queue struct {
	mu      sync.Mutex
	items   []string
	changed chan struct{}
	closed  bool
}

func New() *Queue         { return &Queue{changed: make(chan struct{})} }
func (q *Queue) notify()  { close(q.changed); q.changed = make(chan struct{}) }
func (q *Queue) Len() int { q.mu.Lock(); defer q.mu.Unlock(); return len(q.items) }
func (q *Queue) Push(s string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.closed {
		return false
	}
	q.items = append(q.items, s)
	q.notify()
	return true
}
func (q *Queue) Close() {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.closed {
		q.closed = true
		q.notify()
	}
}
func (q *Queue) Pop(ctx context.Context) (string, error) {
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		q.mu.Lock()
		if !q.closed && len(q.items) > 0 {
			v := q.items[0]
			q.items[0] = ""
			q.items = q.items[1:]
			q.mu.Unlock()
			return v, nil
		}
		if q.closed {
			q.mu.Unlock()
			return "", io.EOF
		}
		signal := q.changed
		q.mu.Unlock()
		select {
		case <-signal:
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
}
