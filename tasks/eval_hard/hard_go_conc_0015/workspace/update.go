package editfolio

import "context"

func (s *Store) commit(ctx context.Context, d *Draft) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k := range d.seen {
		if s.data[k].ver != d.base[k].ver {
			return ErrConflict
		}
	}
	if len(d.pending) > 0 {
		s.rev++
	}
	for k, c := range d.pending {
		c.ver = s.rev
		if !c.ok {
			delete(s.data, k)
		} else {
			s.data[k] = c
		}
	}
	return nil
}
func (s *Store) Update(ctx context.Context, attempts int, edit func(*Draft) error) error {
	for i := 0; i < max(1, attempts); i++ {
		if e := ctx.Err(); e != nil {
			return e
		}
		d := s.open()
		if e := edit(d); e != nil {
			return e
		}
		e := s.commit(ctx, d)
		if e != ErrConflict {
			return e
		}
	}
	return ErrConflict
}
