package pickstride

import "sync"

type Bead struct {
	Ticket int
	Tone   int
}
type Carousel struct {
	mu      sync.Mutex
	entries []Bead
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Carousel) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Bead{Ticket: m.serial, Tone: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Carousel) Pending() []Bead {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Bead(nil), m.entries...)
}

// Sample commits one selection. Removing and returning the selection is atomic.
func (m *Carousel) Sample(n int) []Bead {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Bead
	remaining := make([]Bead, 0, len(m.entries))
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
