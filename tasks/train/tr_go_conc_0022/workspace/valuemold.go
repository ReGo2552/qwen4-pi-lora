package valuemold

// Quote calls a client-supplied device callback outside the register lock.
func (d *Mold) Quote(f func(int) int) {
	d.mu.Lock()
	sample := d.asking
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.asking = max(d.floor, min(sample, answer))
	d.quotes++
}
