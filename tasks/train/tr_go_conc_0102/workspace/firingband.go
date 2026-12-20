package firingband

type Page struct{ length int }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "reset":
		s.length = 0
	case "temp":
		if n >= 60 || (n > 50 && s.length > 0) {
			s.length++
		} else if n < 50 && s.length > 0 {
			v := s.length
			s.length = 0
			return []int{v}
		}
	}
	return nil
}
func (s *Page) Finish() []int {
	if s.length > 0 {
		return []int{s.length}
	}
	return nil
}
