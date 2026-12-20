package caliperpair

type Page struct {
	lo, hi int
	a, b   bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "low":
		s.lo = n
		s.a = true
	case "high":
		s.hi = n
		s.b = true
	case "measure":
		if s.a && s.b && n >= s.lo && n <= s.hi {
			x, y := n-s.lo, s.hi-n
			if y > x {
				x = y
			}
			return []int{x}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
