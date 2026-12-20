package crossslips

import "context"

func (b *Board) fits(word []glyph) bool {
	for _, g := range word {
		occupied, ok := b.cells[g.at]
		if !ok {
			continue
		}
		if occupied.writers[g.axis] != 0 {
			return false
		}
	}
	return true
}

// Can samples availability without writing letters or reserving any squares.
func (b *Board) Can(word Word) (bool, error) {
	row, e := b.layout(word)
	if e != nil {
		return false, e
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.fits(row), nil
}
func (b *Board) Place(ctx context.Context, word Word) (Ticket, error) {
	row, e := b.layout(word)
	if e != nil {
		return Ticket{}, e
	}
	for {
		b.mu.Lock()
		if err := ctx.Err(); err != nil {
			b.mu.Unlock()
			return Ticket{}, err
		}
		if b.fits(row) {
			b.serial++
			id := b.serial
			for _, g := range row {
				occupied := b.cells[g.at]
				occupied.letter = g.letter
				occupied.writers[g.axis] = id
				b.cells[g.at] = occupied
			}
			b.proofs[id] = row
			b.mu.Unlock()
			return Ticket{b, id}, nil
		}
		wake := b.changed
		b.waiters++
		b.mu.Unlock()
		select {
		case <-wake:
		case <-ctx.Done():
		}
		b.mu.Lock()
		b.waiters--
		b.mu.Unlock()
	}
}
