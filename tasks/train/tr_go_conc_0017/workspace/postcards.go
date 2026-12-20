package postcards

// Dispatch calls a client-supplied device callback outside the register lock.
func (d *Tray) Dispatch(f func(int) int) {
	d.mu.Lock()
	sample := d.cards
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	approved := max(0, min(answer, d.cards))
	d.cards -= approved
	d.sent += approved
	d.lastBatch = approved
}
