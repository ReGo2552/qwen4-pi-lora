package slowglaze

import "sync"

type Pot struct {
	Ticket int
	Drying int
}
type Table struct {
	mu      sync.Mutex
	entries []Pot
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Table) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Pot{Ticket: m.serial, Drying: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Table) Pending() []Pot {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Pot(nil), m.entries...)
}

// Prioritize commits one selection. Removing and returning the selection is atomic.
func (m *Table) Prioritize(n int) []Pot {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Pot
	remaining := make([]Pot, 0, len(m.entries))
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
