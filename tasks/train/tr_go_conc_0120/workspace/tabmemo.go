package notebooktabs

import "sync"

type Memo struct {
	mu       sync.Mutex
	byWindow map[int][]int
}

func (m *Memo) Remember(id int, p *Page) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.byWindow == nil {
		m.byWindow = map[int][]int{}
	}
	m.byWindow[id] = append([]int(nil), p.tabs...)
}
func (m *Memo) Recall(id int, dst *Page) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	tabs, ok := m.byWindow[id]
	if !ok {
		return false
	}
	dst.tabs = tabs
	return true
}
