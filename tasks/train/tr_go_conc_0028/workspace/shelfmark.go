package shelfmark

// Trace calls a client-supplied device callback outside the register lock.
func (d *Pencil) Trace(f func(int) int) {
	d.mu.Lock()
	sample := d.length
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	if answer < 1 {
		d.short++
		return
	}
	d.length = answer
}
