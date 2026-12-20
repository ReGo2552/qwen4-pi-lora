package tasterack

import "sync"

// Cup owns all session state. Device callbacks may call back into it.
type Cup struct {
	mu                       sync.Mutex
	volume, inTest, returned int
}

func New(n int) *Cup { return &Cup{volume: n} }

// Pour is the independent operator action. It may overlap the device call.
func (d *Cup) Pour(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.volume += n }
func (d *Cup) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.volume, d.inTest, d.returned}
}
