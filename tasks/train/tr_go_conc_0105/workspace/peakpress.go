package peakpress

type Page struct {
	prev   int
	have   bool
	rising bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "break":
		*s = Page{}
	case "hit":
		if !s.have {
			s.prev = n
			s.have = true
			break
		}
		if s.prev == n {
			s.rising = false
			break
		}
		old := s.prev
		was := s.rising
		s.rising = n > old
		s.prev = n
		if was && n < old {
			return []int{old}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
