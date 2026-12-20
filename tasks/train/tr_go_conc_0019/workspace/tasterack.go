package tasterack

// Taste calls a client-supplied device callback outside the register lock.
func (d *Cup) Taste(f func(int) int) {
	d.mu.Lock()
	sample := d.volume
	d.volume -= sample
	d.inTest += sample
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	left := max(0, min(sample, answer))
	d.volume = left
	d.inTest -= sample
	d.returned += left
}
