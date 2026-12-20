package rulerhinge

import "sync"

type Rulers struct {
	mu    sync.Mutex
	stock *Mount
}

func (r *Rulers) Mount(m *Mount) { r.mu.Lock(); defer r.mu.Unlock(); r.stock = m }
func (r *Rulers) Detach(who *Mount) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stock == nil {
		return false
	}
	r.stock = nil
	return true
}
func (r *Rulers) Measure(k int) (Reading, bool) {
	r.mu.Lock()
	m := r.stock
	r.mu.Unlock()
	if m == nil {
		return Reading{}, false
	}
	return m.Try(k)
}
