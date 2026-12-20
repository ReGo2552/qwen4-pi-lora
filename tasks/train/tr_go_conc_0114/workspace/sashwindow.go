package sashwindow

type Page struct {
	origin int
	active bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "set":
		s.origin = n
		s.active = true
	case "slide":
		if s.active {
			s.origin += n
		}
	case "unset":
		s.active = false
	case "hit":
		if s.active {
			return []int{s.origin - n}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
