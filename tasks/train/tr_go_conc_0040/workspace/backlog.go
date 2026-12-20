package dryrelease

import "sync"

type Ceramic struct {
	Ticket int
	Due    int
}
type Rack struct {
	mu      sync.Mutex
	entries []Ceramic
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Rack) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Ceramic{Ticket: m.serial, Due: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Rack) Pending() []Ceramic {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Ceramic(nil), m.entries...)
}

// Unload commits one selection. Removing and returning the selection is atomic.
func (m *Rack) Unload(n int) []Ceramic {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Ceramic
	remaining := make([]Ceramic, 0, len(m.entries))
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
