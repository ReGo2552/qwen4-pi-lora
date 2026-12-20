package chimephase

type Page struct{ period, phase int }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "sethours":
		if n > 0 {
			s.period = n
			s.phase = 0
		}
	case "ticks":
		if n > 0 && s.period > 0 {
			s.phase += n
			q := s.phase / s.period
			s.phase = 0
			if q > 0 {
				return []int{q}
			}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
