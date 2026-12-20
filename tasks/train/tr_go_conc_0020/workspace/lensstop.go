package lensstop

// Autofocus calls a client-supplied device callback outside the register lock.
func (d *Lens) Autofocus(f func(int) int) {
	d.mu.Lock()
	sample := d.setting
	stamp := d.manual
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.manual >= stamp {
		d.setting = answer
		d.accepted++
	}
}
