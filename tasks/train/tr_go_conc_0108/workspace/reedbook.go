package reedclocks

import "sync"

type ReedBook struct {
	mu    sync.Mutex
	lanes map[int]*Page
}

func NewBook() *ReedBook { return &ReedBook{lanes: map[int]*Page{}} }
func (b *ReedBook) Play(l int, kind string, n int) []int {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.lanes[l]
	if p == nil {
		p = new(Page)
		b.lanes[l] = p
	}
	return p.Input(kind, n)
}
func (b *ReedBook) Fork(from, to int) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	p := b.lanes[from]
	if p == nil || b.lanes[to] != nil {
		return false
	}
	dup := *p
	b.lanes[to] = &dup
	return true
}
