package mirrortray

import "sync"

type Medal struct {
	Ticket int
	Series int
}
type Case struct {
	mu      sync.Mutex
	entries []Medal
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Case) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Medal{Ticket: m.serial, Series: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Case) Pending() []Medal {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Medal(nil), m.entries...)
}

// Bookend commits one selection. Removing and returning the selection is atomic.
func (m *Case) Bookend(n int) []Medal {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Medal
	remaining := make([]Medal, 0, len(m.entries))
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
