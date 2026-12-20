package mosaicseal

import "sync"

// Panel owns all session state. Device callbacks may call back into it.
type Panel struct {
	mu                      sync.Mutex
	shade, sealed, rejected int
}

func New(n int) *Panel { return &Panel{shade: n} }

// Seal is the independent operator action. It may overlap the device call.
func (d *Panel) Seal(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.shade = n; d.sealed = 1 }
func (d *Panel) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.shade, d.sealed, d.rejected}
}
