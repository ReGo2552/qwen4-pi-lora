package tagbasket

import "sync"

type Piece struct {
	Ticket int
	Label  int
}
type Basket struct {
	mu      sync.Mutex
	entries []Piece
	serial  int
}

// Post accepts an item and returns a stable, strictly increasing ticket.
func (m *Basket) Post(v int) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.serial++
	m.entries = append(m.entries, Piece{Ticket: m.serial, Label: v})
	return m.serial
}

// Pending returns a detached copy; callers do not own internal storage.
func (m *Basket) Pending() []Piece {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Piece(nil), m.entries...)
}

// Collect commits one selection. Removing and returning the selection is atomic.
func (m *Basket) Collect(n int) []Piece {
	m.mu.Lock()
	defer m.mu.Unlock()
	flags := selectBatch(m.entries, n)
	var batch []Piece
	remaining := make([]Piece, 0, len(m.entries))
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
