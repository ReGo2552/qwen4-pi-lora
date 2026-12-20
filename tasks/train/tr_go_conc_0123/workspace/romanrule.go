package romanrule

type Page struct {
	prev, sum int
	have      bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "token":
		if n <= 0 {
			break
		}
		if s.have {
			if s.prev <= n {
				s.sum -= s.prev
			} else {
				s.sum += s.prev
			}
		}
		s.prev = n
		s.have = true
	case "total":
		r := s.Finish()
		*s = Page{}
		return r
	}
	return nil
}
func (s *Page) Finish() []int {
	if s.have {
		return []int{s.sum + s.prev}
	}
	return nil
}
