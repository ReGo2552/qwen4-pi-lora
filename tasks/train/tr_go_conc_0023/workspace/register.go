package loomticket

import "sync"

// Bobbin owns all session state. Device callbacks may call back into it.
type Bobbin struct {
	mu                      sync.Mutex
	spool, pending, printed int
}

func New(n int) *Bobbin { return &Bobbin{spool: n, pending: 1} }

// Replace is the independent operator action. It may overlap the device call.
func (d *Bobbin) Replace(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.spool = n; d.pending++ }
func (d *Bobbin) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.spool, d.pending, d.printed}
}
