package punchstrip

import (
	"context"
	"sync"
)

type StampRack struct {
	mu      sync.Mutex
	queue   [][]int
	changed chan struct{}
}

func NewRack() *StampRack { return &StampRack{changed: make(chan struct{})} }
func (s *StampRack) Post(strip []int) {
	if len(strip) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.queue = append(s.queue, strip)
	close(s.changed)
	s.changed = make(chan struct{})
}
func (s *StampRack) Take(ctx context.Context) ([]int, error) {
	for {
		s.mu.Lock()
		if len(s.queue) > 0 {
			v := s.queue[0]
			s.queue = s.queue[1:]
			s.mu.Unlock()
			return v, nil
		}
		ch := s.changed
		s.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
