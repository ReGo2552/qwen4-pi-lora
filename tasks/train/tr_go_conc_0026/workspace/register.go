package cupboardpin

import "sync"

// Cooler owns all session state. Device callbacks may call back into it.
type Cooler struct {
	mu                        sync.Mutex
	profile, pinned, requests int
}

func New(n int) *Cooler { return &Cooler{profile: n, pinned: -1} }

// Pin is the independent operator action. It may overlap the device call.
func (d *Cooler) Pin(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.pinned = n; d.profile = n }
func (d *Cooler) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.profile, d.pinned, d.requests}
}
