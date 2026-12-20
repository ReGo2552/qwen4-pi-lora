package combroll

import "sync"

type Coil struct {
	Ticket int
	Gauge  int
}
type Feeder struct {
	mu      sync.Mutex
	entries []Coil
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Feeder) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Coil{Ticket: m.serial, Gauge: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Feeder) Pending() []Coil {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Coil(nil), m.entries...)
}

// Thread commits one selection. Removing and returning the selection is atomic.
func (m *Feeder) Thread(n int) []Coil {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Coil
	remaining := make([]Coil, 0, len(m.entries))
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
