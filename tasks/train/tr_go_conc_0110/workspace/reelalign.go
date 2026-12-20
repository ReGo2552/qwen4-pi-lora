package reelalign

type Page struct {
	pos, goal int
	active    bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "zero":
		s.pos = n
	case "goal":
		s.goal = n
		s.active = true
	case "move":
		a := s.pos
		s.pos += n
		b := s.pos
		if s.active && ((a < s.goal && s.goal <= b) || (a > s.goal && s.goal > b)) {
			s.active = false
			return []int{s.goal}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
