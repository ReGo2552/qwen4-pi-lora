package dialunwrap

type Page struct {
	prev  int
	seen  bool
	dirty bool
	sum   int
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "tick":
		if n < 0 || n > 9 {
			break
		}
		if s.seen {
			s.sum += n - s.prev
		}
		s.prev = n
		s.seen = true
		s.dirty = true
	case "report":
		vals := s.Finish()
		s.sum = 0
		s.dirty = false
		return vals
	case "clear":
		*s = Page{}
	}
	return nil
}
func (s *Page) Finish() []int {
	if s.dirty {
		return []int{s.sum}
	}
	return nil
}
