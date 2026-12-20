package valuemold

import "sync"

// Mold owns all session state. Device callbacks may call back into it.
type Mold struct {
	mu                    sync.Mutex
	asking, floor, quotes int
}

func New(n int) *Mold { return &Mold{asking: n + 10, floor: n} }

// MarkDown is the independent operator action. It may overlap the device call.
func (d *Mold) MarkDown(n int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if n < d.asking {
		d.asking = n
	}
}
func (d *Mold) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.asking, d.floor, d.quotes}
}
