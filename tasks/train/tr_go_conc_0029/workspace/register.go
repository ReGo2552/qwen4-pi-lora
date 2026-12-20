package ratiomill

import "sync"

// Mill owns all session state. Device callbacks may call back into it.
type Mill struct {
	mu                  sync.Mutex
	raw, pitch, display int
}

func New(n int) *Mill { return &Mill{raw: n, pitch: 1, display: n} }

// ChangePitch is the independent operator action. It may overlap the device call.
func (d *Mill) ChangePitch(n int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.pitch = n
	d.display = d.raw * n
}
func (d *Mill) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.raw, d.pitch, d.display}
}
