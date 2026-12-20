package stampfilm

import "sync"

// Strip owns all session state. Device callbacks may call back into it.
type Strip struct {
	mu                   sync.Mutex
	frame, dose, discard int
}

func New(n int) *Strip { return &Strip{frame: 1, dose: n} }

// Advance is the independent operator action. It may overlap the device call.
func (d *Strip) Advance(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.frame += n; d.dose = 0 }
func (d *Strip) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.frame, d.dose, d.discard}
}
