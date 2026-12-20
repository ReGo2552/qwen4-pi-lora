package offsetscale

import "sync"

// Indicator owns all session state. Device callbacks may call back into it.
type Indicator struct {
	mu                      sync.Mutex
	display, units, retared int
}

func New(n int) *Indicator { return &Indicator{display: n, units: n} }

// Pulse is the independent operator action. It may overlap the device call.
func (d *Indicator) Pulse(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.display += n; d.units += n }
func (d *Indicator) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.display, d.units, d.retared}
}
