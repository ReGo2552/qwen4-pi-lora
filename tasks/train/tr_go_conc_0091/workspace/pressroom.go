package threadresidue

import "sync"

type Round struct {
	mu      sync.Mutex
	pending map[int]Mark
}

func (r *Round) Queue(m Mark) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending == nil {
		r.pending = make(map[int]Mark)
	}
	r.pending[m.Key] = m
}
func (r *Round) Dispatch(target *Mount) uint64 {
	r.mu.Lock()
	old := r.pending
	r.mu.Unlock()
	rows := make([]Mark, 0, len(old))
	for _, m := range old {
		rows = append(rows, m)
	}
	return target.Patch(rows...)
}
