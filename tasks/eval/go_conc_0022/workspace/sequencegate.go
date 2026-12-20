package sequencegate

import (
	"sync"
)

type Receipt struct {
	Seq  int
	Text string
}
type Gate struct {
	mu   sync.Mutex
	next int
	held map[int]Receipt
}

func New(first int) *Gate { return &Gate{next: first, held: make(map[int]Receipt)} }
func (g *Gate) Next() int { g.mu.Lock(); defer g.mu.Unlock(); return g.next }
func (g *Gate) Submit(r Receipt) []Receipt {
	g.mu.Lock()
	defer g.mu.Unlock()
	if r.Seq < g.next {
		return nil
	}
	g.held[r.Seq] = r
	var sent []Receipt
	for {
		ready, ok := g.held[g.next]
		if !ok {
			break
		}
		delete(g.held, g.next)
		g.next++
		sent = append(sent, ready)
	}
	return sent
}
