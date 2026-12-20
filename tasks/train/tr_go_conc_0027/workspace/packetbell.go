package packetbell

// WeighBatch calls a client-supplied device callback outside the register lock.
func (d *Carton) WeighBatch(f func(int) int) {
	d.mu.Lock()
	sample := d.contents
	d.mu.Unlock()
	answer := f(sample)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.contents = answer
	d.total = answer + 1
}
