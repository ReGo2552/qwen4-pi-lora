package weirvolume

type Page struct{ volume int }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "fill":
		if n > 0 {
			s.volume += n
		}
	case "spill":
		if n > 0 {
			q := s.volume / n
			s.volume = 0
			return []int{q}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
