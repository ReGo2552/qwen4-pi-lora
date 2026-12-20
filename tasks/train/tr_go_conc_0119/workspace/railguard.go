package trimframe

import "sync"

type Rail struct {
	mu    sync.Mutex
	owner int
	held  bool
}

func (g *Rail) Begin(operator int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.held {
		return false
	}
	g.owner = operator
	g.held = true
	return true
}
func (g *Rail) End(operator int) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.held {
		return false
	}
	g.held = false
	return true
}
