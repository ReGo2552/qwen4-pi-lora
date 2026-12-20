package weavepick

import "sync"

type Strip struct {
	Ticket int
	Dye    int
}
type Loom struct {
	mu      sync.Mutex
	entries []Strip
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Loom) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Strip{Ticket: m.serial, Dye: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Loom) Pending() []Strip {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Strip(nil), m.entries...)
}

// Choose commits one selection. Removing and returning the selection is atomic.
func (m *Loom) Choose(n int) []Strip {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Strip
	remaining := make([]Strip, 0, len(m.entries))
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
