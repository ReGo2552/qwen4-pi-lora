package torchrow

import "sync"

type Blank struct {
	Ticket int
	Band   int
}
type Cradle struct {
	mu      sync.Mutex
	entries []Blank
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Cradle) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Blank{Ticket: m.serial, Band: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Cradle) Pending() []Blank {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Blank(nil), m.entries...)
}

// Stack commits one selection. Removing and returning the selection is atomic.
func (m *Cradle) Stack(n int) []Blank {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Blank
	remaining := make([]Blank, 0, len(m.entries))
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
