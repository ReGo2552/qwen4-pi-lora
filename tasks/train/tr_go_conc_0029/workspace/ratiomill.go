package ratiomill

// Regrade calls a client-supplied device callback outside the register lock.
func (d *Mill) Regrade(f func(int) int) {
	d.mu.Lock()
	sample := d.raw
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.raw = answer
	d.display = d.raw
}
