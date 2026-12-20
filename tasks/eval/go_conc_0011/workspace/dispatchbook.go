package dispatchbook

import (
	"slices"
	"sort"
	"sync"
)

type Book struct {
	mu     sync.RWMutex
	routes map[string][]string
}

func New() *Book { return &Book{routes: make(map[string][]string)} }
func (b *Book) Put(id string, stops []string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.routes[id] = slices.Clone(stops)
}
func (b *Book) View(id string) ([]string, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()
	stops, ok := b.routes[id]
	return stops, ok
}
func (b *Book) Remove(id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if _, ok := b.routes[id]; !ok {
		return false
	}
	delete(b.routes, id)
	return true
}
func (b *Book) List() []string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	names := make([]string, 0, len(b.routes))
	for n := range b.routes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}
