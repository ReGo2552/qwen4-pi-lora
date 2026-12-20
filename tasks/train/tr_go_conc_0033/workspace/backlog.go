package tilematch

import "sync"

type Tile struct {
	Ticket int
	Width  int
}
type Bench struct {
	mu      sync.Mutex
	entries []Tile
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Bench) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Tile{Ticket: m.serial, Width: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Bench) Pending() []Tile {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Tile(nil), m.entries...)
}

// Fit commits one selection. Removing and returning the selection is atomic.
func (m *Bench) Fit(n int) []Tile {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Tile
	remaining := make([]Tile, 0, len(m.entries))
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
