package tilerotation

type Page struct {
	angle, last int
	printed     bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "spin":
		s.angle = (s.angle + n) % 4
	case "reset":
		s.angle = 0
	case "show":
		if !s.printed || s.angle != s.last {
			s.printed = true
			s.last = s.angle
			return []int{s.angle}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
