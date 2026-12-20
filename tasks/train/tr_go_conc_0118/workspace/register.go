package punchlineexchange

import (
	"context"
	"sync"
)

type caller struct {
	mine    string
	ctx     context.Context
	partner string
	paired  bool
	ready   chan struct{}
}
type Table struct {
	mu      sync.Mutex
	waiting map[int]*caller
}

func New() *Table { return &Table{waiting: make(map[int]*caller)} }
func (t *Table) Occupied(id int) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	r := t.waiting[id]
	return r != nil && r.ctx.Err() == nil
}

// Retire only your registration; a fresh pair may already have taken your table number.
func (t *Table) withdraw(id int, who *caller) (string, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if who.paired {
		return "", who.ctx.Err()
	}
	if t.waiting[id] == who {
		delete(t.waiting, id)
	}
	return "", who.ctx.Err()
}
