package edition

import (
	"context"
	"sync"
)

type Edition struct {
	mu      sync.Mutex
	rev     int
	text    string
	changed chan struct{}
}

func NewEdition(initial string) *Edition {
	return &Edition{text: initial, changed: make(chan struct{})}
}
func (e *Edition) Current() (int, string) { e.mu.Lock(); defer e.mu.Unlock(); return e.rev, e.text }
func (e *Edition) Replace(text string) int {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.rev++
	e.text = text
	close(e.changed)
	e.changed = make(chan struct{})
	return e.rev
}
func (e *Edition) WaitAfter(ctx context.Context, rev int) (int, string, error) {
	for {
		e.mu.Lock()
		if e.rev >= rev {
			n, s := e.rev, e.text
			e.mu.Unlock()
			return n, s, nil
		}
		changed := e.changed
		e.mu.Unlock()
		select {
		case <-ctx.Done():
			return 0, "", ctx.Err()
		case <-changed:
		}
	}
}
