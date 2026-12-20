package chordmask

type Page struct{ mask uint8 }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "tap":
		if 0 <= n && n < 8 {
			s.mask |= 1 << n
		}
	case "rest":
		s.mask = 0
	case "print":
		var out []int
		for i := 0; i < 8; i++ {
			if s.mask&(1<<i) != 0 {
				out = append(out, i)
			}
		}
		return out
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
