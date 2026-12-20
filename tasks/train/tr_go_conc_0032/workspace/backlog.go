package chargeboat

import "sync"

type Crate struct {
	Ticket int
	Mass   int
}
type Barge struct {
	mu      sync.Mutex
	entries []Crate
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Barge) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Crate{Ticket: m.serial, Mass: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Barge) Pending() []Crate {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Crate(nil), m.entries...)
}

// Load commits one selection. Removing and returning the selection is atomic.
func (m *Barge) Load(n int) []Crate {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Crate
	remaining := make([]Crate, 0, len(m.entries))
	for i, r := range m.entries {
		if flags[i] {
			batch = append(batch, r)
		} else {
			remaining = append(remaining, r)
		}
	}
	m.entries = remaining
	return batch
}
