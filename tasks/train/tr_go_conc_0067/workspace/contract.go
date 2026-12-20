package heatcredits

import "sync"

type Station struct {
	mu           sync.Mutex
	limit, stock int
}

func New(n int) *Station { n = max(0, n); return &Station{limit: n, stock: n} }

var reserveHeat = reserveSingle

func (s *Station) Start(n int) bool { return reserveHeat(s, n) }

// A manual start consumes only one credit at a time.
func reserveSingle(s *Station, n int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if n != 1 || s.stock == 0 {
		return false
	}
	s.stock--
	return true
}
func (s *Station) Tick() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stock < s.limit {
		s.stock++
	}
}
func (s *Station) Stock() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.stock
}
