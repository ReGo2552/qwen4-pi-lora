package frostplate

import (
	"context"
	"sync"
)

type edgeSlot struct {
	values [2]int
	marks  uint8
	ready  chan struct{}
}
type StencilLedger struct {
	mu    sync.Mutex
	seams map[int]*edgeSlot
}

func (s *StencilLedger) slot(y int) *edgeSlot {
	if s.seams == nil {
		s.seams = map[int]*edgeSlot{}
	}
	p := s.seams[y]
	if p == nil {
		p = &edgeSlot{ready: make(chan struct{})}
		s.seams[y] = p
	}
	return p
}
func (s *StencilLedger) Mark(y int, after bool, level int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.slot(y)
	k := 0
	if !after {
		k = 1
	}
	bit := uint8(1 << k)
	if p.marks&bit != 0 {
		return false
	}
	p.values[k] = level
	p.marks |= bit
	if p.marks == 3 {
		close(p.ready)
	}
	return true
}
func (s *StencilLedger) Wait(ctx context.Context, y int) ([2]int, error) {
	s.mu.Lock()
	p := s.slot(y)
	ch := p.ready
	s.mu.Unlock()
	select {
	case <-ch:
		s.mu.Lock()
		v := p.values
		s.mu.Unlock()
		return v, nil
	case <-ctx.Done():
		return [2]int{}, ctx.Err()
	}
}
