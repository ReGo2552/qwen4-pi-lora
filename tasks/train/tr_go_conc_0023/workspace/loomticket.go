package loomticket

// Label calls a client-supplied device callback outside the register lock.
func (d *Bobbin) Label(f func(int) int) {
	d.mu.Lock()
	sample := d.spool
	batch := d.pending
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	if answer >= 0 {
		d.pending = 0
		d.printed += batch
	}
}
