package thumbnailpool

import (
	"bytes"
	"sort"
	"sync"
)

type Stager struct {
	mu    sync.Mutex
	buf   []byte
	items map[string][]byte
}

func New(size int) *Stager {
	if size < 1 {
		size = 1
	}
	return &Stager{buf: make([]byte, size), items: make(map[string][]byte)}
}
func (s *Stager) Store(name string, data []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := copy(s.buf, data)
	s.items[name] = s.buf[:n]
}
func (s *Stager) Pull(name string) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.items[name]
	return bytes.Clone(v), ok
}
func (s *Stager) Drop(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.items[name]
	delete(s.items, name)
	return ok
}
func (s *Stager) Names() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []string
	for name := range s.items {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
