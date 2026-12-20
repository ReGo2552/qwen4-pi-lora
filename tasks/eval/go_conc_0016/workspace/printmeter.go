package printmeter

import (
	"sync"
)

type Meter struct {
	mu    sync.Mutex
	total map[string]int64
}

func New() *Meter { return &Meter{total: make(map[string]int64)} }
func (m *Meter) Add(press string, n int64) {
	if n <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.total[press] += n
}
func (m *Meter) Peek(press string) int64 { m.mu.Lock(); defer m.mu.Unlock(); return m.total[press] }
func (m *Meter) Take(press string) int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := m.total[press]
	clear(m.total)
	return n
}
func (m *Meter) Total() int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	var n int64
	for _, count := range m.total {
		n += count
	}
	return n
}
