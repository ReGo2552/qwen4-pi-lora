package atlasview

import (
	"errors"
	"sync"
)

var ErrClosed = errors.New("atlas closed")

type image struct {
	id            int
	name          string
	loans         int
	old, cleaning bool
}
type Shelf struct {
	mu     sync.Mutex
	latest *image
	all    map[int]*image
	closed bool
	retire func(int, string)
	change chan struct{}
}
type Lease struct {
	s       *Shelf
	p       *image
	Version int
	Name    string
	once    sync.Once
}

func New(name string, retire func(int, string)) *Shelf {
	g := &image{id: 1, name: name}
	return &Shelf{latest: g, all: map[int]*image{1: g}, retire: retire, change: make(chan struct{})}
}
func (s *Shelf) Stats() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.all) }
func (s *Shelf) Open() (*Lease, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ErrClosed
	}
	g := s.latest
	g.loans++
	return &Lease{s: s, p: g, Version: g.id, Name: g.name}, nil
}
func (s *Shelf) Replace(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	prev := s.latest
	g := &image{id: prev.id + 1, name: name}
	s.latest = g
	s.all[g.id] = g
	prev.old = true
	s.reap(prev)
	return nil
}
