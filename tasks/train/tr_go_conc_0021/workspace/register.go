package warpboard

import "sync"

// Harness owns all session state. Device callbacks may call back into it.
type Harness struct {
	mu                         sync.Mutex
	tension, ceiling, attempts int
}

func New(n int) *Harness { return &Harness{tension: n, ceiling: 2*n + 8} }

// SetCeiling is the independent operator action. It may overlap the device call.
func (d *Harness) SetCeiling(n int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ceiling = n
	if d.tension > d.ceiling {
		d.tension = d.ceiling
	}
}
func (d *Harness) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.tension, d.ceiling, d.attempts}
}
