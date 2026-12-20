package reelalign

import "sync"

type Spindle struct {
	mu         sync.Mutex
	goal       int
	generation uint64
	armed      bool
}

func (s *Spindle) Target(n int) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.goal = n
	s.generation++
	s.armed = true
	return s.generation
}
func (s *Spindle) Cross(pass uint64, a, b int) (int, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	g := s.goal
	if !s.armed || !((a < g && g <= b) || (a > g && g >= b)) {
		return 0, false
	}
	s.armed = false
	return g, true
}
