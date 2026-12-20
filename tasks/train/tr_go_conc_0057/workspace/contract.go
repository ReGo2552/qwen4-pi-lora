package firedglass

import (
	"sync"
)

type Rack struct {
	mu   sync.Mutex
	left int
	done chan struct{}
}

func New(n int) *Rack {
	r := &Rack{left: max(0, n), done: make(chan struct{})}
	if r.left == 0 {
		close(r.done)
	}
	return r
}
func (r *Rack) Done() <-chan struct{} { return r.done }
func (r *Rack) Left() int             { r.mu.Lock(); defer r.mu.Unlock(); return r.left }
