package firedglass

import ()

func (r *Rack) Record(n int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n <= 0 || r.left == 0 {
		return
	}
	if n == r.left {
		r.left = 0
		close(r.done)
		return
	}
	r.left -= n
}
