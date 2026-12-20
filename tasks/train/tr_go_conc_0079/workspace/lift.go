package crossslips

// Lift invalidates exactly one ticket and preserves the other word at a crossing.
func (b *Board) Lift(t Ticket) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if t.owner != b {
		return false
	}
	row, exists := b.proofs[t.number]
	if !exists {
		return false
	}
	for _, g := range row {
		item := b.cells[g.at]
		item.writers[g.axis] = 0
		if item.writers[0] == 0 || item.writers[1] == 0 {
			delete(b.cells, g.at)
		} else {
			b.cells[g.at] = item
		}
	}
	delete(b.proofs, t.number)
	close(b.changed)
	b.changed = make(chan struct{})
	return true
}
