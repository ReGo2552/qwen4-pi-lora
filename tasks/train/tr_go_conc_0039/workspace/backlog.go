package tailguard

import "sync"

type Entry struct {
	Ticket int
	Code   int
}
type Drum struct {
	mu      sync.Mutex
	entries []Entry
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Drum) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Entry{Ticket: m.serial, Code: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Drum) Pending() []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Entry(nil), m.entries...)
}

// Archive commits one selection. Removing and returning the selection is atomic.
func (m *Drum) Archive(n int) []Entry {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Entry
	remaining := make([]Entry, 0, len(m.entries))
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
