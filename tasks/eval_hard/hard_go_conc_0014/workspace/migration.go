package rendergrid

import "context"

func (g *Grid) Begin(ctx context.Context, key int) (*Session, error) {
	for {
		g.mu.Lock()
		if e := ctx.Err(); e != nil {
			g.mu.Unlock()
			return nil, e
		}
		if g.proposed == nil {
			owner := owner(g.names, key)
			g.holds[key]++
			g.mu.Unlock()
			return &Session{Key: key, Owner: owner, grid: g}, nil
		}
		w := g.wake
		g.mu.Unlock()
		select {
		case <-w:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
func (g *Grid) Change(ctx context.Context, names []string) error {
	seen := map[string]bool{}
	for _, k := range names {
		if k == "" || seen[k] {
			return ErrLayout
		}
		seen[k] = true
	}
	if len(names) == 0 {
		return ErrLayout
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.proposed != nil {
		return ErrBusy
	}
	g.proposed = append([]string(nil), names...)
	g.signal()
	for {
		if e := ctx.Err(); e != nil {
			g.proposed = nil
			return e
		}
		draining := false
		for range g.holds {
			draining = true
			break
		}
		if !draining {
			g.names = g.proposed
			g.proposed = nil
			g.signal()
			return nil
		}
		w := g.wake
		g.mu.Unlock()
		select {
		case <-w:
		case <-ctx.Done():
		}
		g.mu.Lock()
	}
}
