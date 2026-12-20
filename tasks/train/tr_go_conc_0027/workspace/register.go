package packetbell

import "sync"

// Carton owns all session state. Device callbacks may call back into it.
type Carton struct {
	mu                    sync.Mutex
	contents, wrap, total int
}

func New(n int) *Carton { return &Carton{contents: n, wrap: 1, total: n + 1} }

// AdjustWrap is the independent operator action. It may overlap the device call.
func (d *Carton) AdjustWrap(n int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.wrap = n
	d.total = d.contents + d.wrap
}
func (d *Carton) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.contents, d.wrap, d.total}
}
