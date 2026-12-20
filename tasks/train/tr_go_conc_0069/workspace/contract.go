package wrapfixtures

import (
	"sync"
)

type Stage struct {
	mu     sync.Mutex
	closed bool
	stack  []func()
}

var drainStage = drainRegistrationOrder

func drainRegistrationOrder(stack []func()) {
	for _, release := range stack {
		release()
	}
}
func (s *Stage) Register(f func()) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed || f == nil {
		return false
	}
	s.stack = append(s.stack, f)
	return true
}
func (s *Stage) Close() {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	seq := s.stack
	s.stack = nil
	s.mu.Unlock()
	drainStage(seq)
}
