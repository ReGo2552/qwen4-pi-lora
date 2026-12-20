package warpboard

// TestWarp calls a client-supplied device callback outside the register lock.
func (d *Harness) TestWarp(f func(int) int) {
	d.mu.Lock()
	sample := d.tension
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tension = max(0, answer)
	d.attempts++
}
