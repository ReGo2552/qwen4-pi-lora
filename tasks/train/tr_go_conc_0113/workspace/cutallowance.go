package cutallowance

type Page struct {
	width, last int
	open        bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "kerf":
		if n >= 0 {
			s.width = n
		}
	case "cut":
		if n <= 0 {
			break
		}
		prev, yes := s.last, s.open
		s.last = n
		s.open = true
		if yes {
			prev += s.width
			if prev < 0 {
				prev = 0
			}
			return []int{prev}
		}
	}
	return nil
}
func (s *Page) Finish() []int {
	if s.open {
		return []int{s.last}
	}
	return nil
}
