package inkcontour

import "sync"

type Overlay struct {
	mu      sync.Mutex
	pending []Mark
}

// Pen and Send may be called by separate tools. A send detaches one batch before invoking submit.
func (o *Overlay) Pen(mark Mark) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.pending = append(o.pending, mark)
}
func (o *Overlay) Send(submit func([]Mark)) {
	o.mu.Lock()
	batch := o.pending
	o.pending = o.pending[:0]
	o.mu.Unlock()
	if len(batch) > 0 {
		submit(batch)
	}
}
