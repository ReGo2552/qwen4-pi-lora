package splicestop

import "sync"

type Cut struct {
	Ticket int
	Mark   int
}
type Buffer struct {
	mu      sync.Mutex
	entries []Cut
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Buffer) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Cut{Ticket: m.serial, Mark: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Buffer) Pending() []Cut {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Cut(nil), m.entries...)
}

// Seal commits one selection. Removing and returning the selection is atomic.
func (m *Buffer) Seal(n int) []Cut {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Cut
	remaining := make([]Cut, 0, len(m.entries))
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
