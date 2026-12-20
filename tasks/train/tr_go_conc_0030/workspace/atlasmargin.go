package atlasmargin

// AddBleed calls a client-supplied device callback outside the register lock.
func (d *Proof) AddBleed(f func(int) int) {
	d.mu.Lock()
	sample := d.pages
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	if answer > 0 {
		d.margin += answer * d.pages
		d.applied += sample
	}
}
