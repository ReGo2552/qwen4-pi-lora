package stampfilm

// Expose calls a client-supplied device callback outside the register lock.
func (d *Strip) Expose(f func(int) int) {
	d.mu.Lock()
	sample := d.dose
	frame := d.frame
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	if frame > d.frame {
		d.discard += max(0, answer)
		return
	}
	d.dose += max(0, answer)
}
