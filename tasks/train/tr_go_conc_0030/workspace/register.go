package atlasmargin

import "sync"

// Proof owns all session state. Device callbacks may call back into it.
type Proof struct {
	mu                     sync.Mutex
	margin, pages, applied int
}

func New(n int) *Proof { return &Proof{margin: n, pages: 1} }

// Cut is the independent operator action. It may overlap the device call.
func (d *Proof) Cut(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.pages += n }
func (d *Proof) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.margin, d.pages, d.applied}
}
