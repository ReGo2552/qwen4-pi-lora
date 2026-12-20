package postcards

import "sync"

// Tray owns all session state. Device callbacks may call back into it.
type Tray struct {
	mu                     sync.Mutex
	cards, sent, lastBatch int
}

func New(n int) *Tray { return &Tray{cards: n} }

// Insert is the independent operator action. It may overlap the device call.
func (d *Tray) Insert(n int) { d.mu.Lock(); defer d.mu.Unlock(); d.cards += n }
func (d *Tray) Inspect() [3]int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return [3]int{d.cards, d.sent, d.lastBatch}
}
