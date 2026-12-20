package badgeconsensus

import "sync"

type Registrar struct {
	mu   sync.Mutex
	next uint64
	last map[int]uint64
}

func (r *Registrar) Register(k int) (uint64, func() bool) {
	r.mu.Lock()
	r.next++
	n := r.next
	if r.last == nil {
		r.last = make(map[int]uint64)
	}
	r.last[k] = n
	r.mu.Unlock()
	return n, func() bool {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.last[k] == 0 {
			return false
		}
		delete(r.last, k)
		return true
	}
}
