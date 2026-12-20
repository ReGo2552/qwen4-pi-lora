package editfolio

import (
	"errors"
	"sync"
)

var ErrConflict = errors.New("draft no longer current")

type cell struct {
	v   string
	ok  bool
	ver int
}
type Store struct {
	mu   sync.Mutex
	data map[string]cell
	rev  int
}
type Draft struct {
	base    map[string]cell
	seen    map[string]bool
	pending map[string]cell
}

func New() *Store { return &Store{data: map[string]cell{}} }
func (s *Store) Read(key string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.data[key]
	return c.v, c.ok
}
func (d *Draft) Get(k string) (string, bool) {
	c, ok := d.pending[k]
	if !ok {
		c = d.base[k]
	}
	return c.v, c.ok
}
func (d *Draft) Put(k, v string) { d.seen[k] = true; d.pending[k] = cell{v: v, ok: true} }
func (d *Draft) Remove(k string) { d.seen[k] = true; d.pending[k] = cell{} }
func (s *Store) open() *Draft {
	s.mu.Lock()
	defer s.mu.Unlock()
	d := &Draft{base: map[string]cell{}, seen: map[string]bool{}, pending: map[string]cell{}}
	for k, c := range s.data {
		d.base[k] = c
	}
	return d
}
