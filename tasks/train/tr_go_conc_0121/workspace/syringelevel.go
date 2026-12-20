package syringelevel

type Page struct{ cap, vol int }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "cap":
		if n >= 0 {
			s.cap = n
			if s.vol < n {
				s.vol = n
			}
		}
	case "draw":
		if n >= 0 {
			s.vol += n
			if s.vol > s.cap {
				s.vol = s.cap
			}
		}
	case "drip":
		if n >= 0 {
			s.vol -= n
			if s.vol < 0 {
				s.vol = 0
			}
		}
	case "read":
		return []int{s.vol}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
