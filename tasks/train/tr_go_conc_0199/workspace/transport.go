package splittape

import (
	"slices"
	"sync"
)

type pageSet struct {
	total int
	items map[int][]Event
	done  bool
}
type MeetPages struct {
	mu   sync.Mutex
	r    *Replica
	runs map[string]*pageSet
}

func NewPages(r *Replica) *MeetPages { return &MeetPages{r: r, runs: map[string]*pageSet{}} }
func (m *MeetPages) Page(run string, n, total int, items []Event) (bool, error) {
	if total <= 0 || n < 0 || n >= total {
		return false, ErrEvent
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	p := m.runs[run]
	if p == nil {
		p = &pageSet{total: total, items: map[int][]Event{}}
		m.runs[run] = p
	}
	if p.total != total {
		return false, ErrCollision
	}
	if old, ok := p.items[n]; ok {
		if !slices.Equal(old, items) {
			return false, ErrCollision
		}
		return p.done, nil
	}
	p.items[n] = slices.Clone(items)
	if n != total-1 {
		return false, nil
	}
	var batch []Event
	for i := 0; i < total; i++ {
		batch = append(batch, p.items[i]...)
	}
	if e := m.r.Absorb(batch); e != nil {
		return false, e
	}
	p.done = true
	return true, nil
}
