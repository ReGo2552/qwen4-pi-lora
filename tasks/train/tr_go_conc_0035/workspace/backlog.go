package sampleflight

import "sync"

type Vial struct {
	Ticket int
	Family int
}
type Board struct {
	mu      sync.Mutex
	entries []Vial
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Board) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Vial{Ticket: m.serial, Family: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Board) Pending() []Vial {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Vial(nil), m.entries...)
}

// Flight commits one selection. Removing and returning the selection is atomic.
func (m *Board) Flight(n int) []Vial {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Vial
	remaining := make([]Vial, 0, len(m.entries))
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
