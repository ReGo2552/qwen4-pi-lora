package atlasview

import "context"

func (s *Shelf) reap(g *image) {
	if !g.old || g.cleaning {
		return
	}
	g.cleaning = true
	go func() {
		s.mu.Lock()
		delete(s.all, g.id)
		close(s.change)
		s.change = make(chan struct{})
		s.mu.Unlock()
		if s.retire != nil {
			s.retire(g.id, g.name)
		}
	}()
}
func (l *Lease) Release() {
	l.once.Do(func() { s := l.s; s.mu.Lock(); defer s.mu.Unlock(); l.p.loans--; s.reap(l.p) })
}
func (s *Shelf) Close(ctx context.Context) error {
	s.mu.Lock()
	if !s.closed {
		s.closed = true
		s.latest.old = true
		s.reap(s.latest)
	}
	for len(s.all) > 0 {
		w := s.change
		s.mu.Unlock()
		select {
		case <-w:
		case <-ctx.Done():
			return ctx.Err()
		}
		s.mu.Lock()
	}
	s.mu.Unlock()
	return nil
}
