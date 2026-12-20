package shelfmark

import "sync"

// Pencil owns all session state. Device callbacks may call back into it.
type Pencil struct {
	mu                     sync.Mutex
	length, minimum, short int
}

func New(n int) *Pencil { return &Pencil{length: n, minimum: 1} }

// RaiseThreshold is the independent operator action. It may overlap the device call.
func (d *Pencil) RaiseThreshold(n int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.minimum = max(d.minimum, n)
}
func (d *Pencil) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.length, d.minimum, d.short}
}
