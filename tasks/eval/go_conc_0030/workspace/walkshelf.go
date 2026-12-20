package walkshelf

import (
	"sort"
	"sync"
)

type Entry struct{ ID, Title string }
type Shelf struct {
	mu    sync.RWMutex
	items map[string]string
}

func New() *Shelf                     { return &Shelf{items: make(map[string]string)} }
func (s *Shelf) Put(id, title string) { s.mu.Lock(); defer s.mu.Unlock(); s.items[id] = title }
func (s *Shelf) Remove(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.items[id]
	delete(s.items, id)
	return ok
}
func (s *Shelf) Lookup(id string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	v, ok := s.items[id]
	return v, ok
}
func (s *Shelf) Walk(visit func(Entry) bool) {
	s.mu.RLock()
	snap := make([]Entry, 0, len(s.items))
	for id, title := range s.items {
		snap = append(snap, Entry{id, title})
	}
	defer s.mu.RUnlock()
	sort.Slice(snap, func(i, j int) bool { return snap[i].ID < snap[j].ID })
	for _, entry := range snap {
		if !visit(entry) {
			return
		}
	}
}
