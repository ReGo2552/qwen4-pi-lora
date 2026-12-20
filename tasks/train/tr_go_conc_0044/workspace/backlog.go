package shadowkit

import "sync"

type Pigment struct {
	Ticket int
	Shade  int
}
type Drawing struct {
	mu      sync.Mutex
	entries []Pigment
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Drawing) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Pigment{Ticket: m.serial, Shade: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Drawing) Pending() []Pigment {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Pigment(nil), m.entries...)
}

// Pair commits one selection. Removing and returning the selection is atomic.
func (m *Drawing) Pair(n int) []Pigment {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Pigment
	remaining := make([]Pigment, 0, len(m.entries))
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
