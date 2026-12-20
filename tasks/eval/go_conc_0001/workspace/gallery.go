package gallery

import (
	"sync"
)

type Frame struct {
	Sequence uint64
	Caption  string
}
type Gallery struct {
	mu      sync.Mutex
	current Frame
	next    int
	clients map[int]chan Frame
}

func NewGallery() *Gallery { return &Gallery{clients: make(map[int]chan Frame)} }
func (g *Gallery) Current() (Frame, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.current, g.current.Sequence > 0
}
func (g *Gallery) Subscribe() (<-chan Frame, func()) {
	g.mu.Lock()
	id := g.next
	g.next++
	ch := make(chan Frame, 1)
	g.clients[id] = ch
	if g.current.Sequence > 0 {
		ch <- g.current
	}
	g.mu.Unlock()
	return ch, func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		if old, ok := g.clients[id]; ok {
			delete(g.clients, id)
			close(old)
		}
	}
}
func (g *Gallery) Publish(text string) Frame {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.current.Sequence++
	g.current.Caption = text
	for _, ch := range g.clients {
		select {
		case ch <- g.current:
		default:
			continue
		}
	}
	return g.current
}
