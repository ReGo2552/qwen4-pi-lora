package yarnhank

import "sync"

type Length struct {
	Ticket int
	Shade  int
}
type Reel struct {
	mu      sync.Mutex
	entries []Length
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Reel) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Length{Ticket: m.serial, Shade: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Reel) Pending() []Length {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Length(nil), m.entries...)
}

// Draw commits one selection. Removing and returning the selection is atomic.
func (m *Reel) Draw(n int) []Length {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Length
	remaining := make([]Length, 0, len(m.entries))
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
