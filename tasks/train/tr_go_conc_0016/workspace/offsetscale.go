package offsetscale

// Retare calls a client-supplied device callback outside the register lock.
func (d *Indicator) Retare(f func(int) int) {
	d.mu.Lock()
	sample := d.display
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.display = answer
	d.retared++
}
