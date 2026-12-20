package mosaicseal

// InspectColor calls a client-supplied device callback outside the register lock.
func (d *Panel) InspectColor(f func(int) int) {
	d.mu.Lock()
	sample := d.shade
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.sealed < 0 {
		d.rejected++
		return
	}
	d.shade = answer
}
