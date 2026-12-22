package sightturn

import "sync"

type History struct {
	mu     sync.Mutex
	r      *Replica
	cache  map[int]Summary
	misses int
}

func NewHistory() *History { return &History{r: New(), cache: map[int]Summary{}} }
func (h *History) Take(e Event) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	_, known := h.r.Lookup(e.Key())
	if er := h.r.Absorb([]Event{e}); er != nil {
		return er
	}
	if !known {
		for cut := range h.cache {
			if cut == e.Beat {
				delete(h.cache, cut)
			}
		}
	}
	return nil
}
func (h *History) At(cut int) Summary {
	h.mu.Lock()
	defer h.mu.Unlock()
	if cached, ok := h.cache[cut]; ok {
		return cached
	}
	all := h.r.Events()
	n := 0
	for n < len(all) && all[n].Beat <= cut {
		n++
	}
	v := project(all[:n])
	h.cache[cut] = v
	h.misses++
	return v
}
func (h *History) Stats() int { h.mu.Lock(); defer h.mu.Unlock(); return h.misses }
