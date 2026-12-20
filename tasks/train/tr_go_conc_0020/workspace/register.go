package lensstop

import "sync"

// Lens owns all session state. Device callbacks may call back into it.
type Lens struct {
	mu                        sync.Mutex
	setting, manual, accepted int
}

func New(n int) *Lens { return &Lens{setting: n} }

// Manual is the independent operator action. It may overlap the device call.
func (d *Lens) Manual(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.setting = n; d.manual++ }
func (d *Lens) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.setting, d.manual, d.accepted}
}
