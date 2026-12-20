package cupboardpin

// SelectProfile calls a client-supplied device callback outside the register lock.
func (d *Cooler) SelectProfile(f func(int) int) {
	d.mu.Lock()
	sample := d.profile
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.requests++
	if d.pinned < 0 {
		d.profile = answer
	} else {
		d.profile = sample
	}
}
