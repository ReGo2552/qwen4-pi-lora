package pigmentundo

import (
	"context"
	"sync"
)

type Studio struct {
	mu   sync.Mutex
	live []int
	when chan struct{}
}

func NewStudio() *Studio { return &Studio{when: make(chan struct{})} }
func (s *Studio) Offer(color int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.live = append(s.live, color)
	close(s.when)
	s.when = make(chan struct{})
}
func (s *Studio) Sample(ctx context.Context, n int) ([]int, error) {
	if n <= 0 {
		return nil, nil
	}
	for {
		s.mu.Lock()
		if len(s.live) > n {
			out := append([]int(nil), s.live[:n]...)
			s.live = s.live[n:]
			s.mu.Unlock()
			return out, nil
		}
		ch := s.when
		s.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
