package rectosign

type Page struct {
	w    int
	used int
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "width":
		if n > 0 {
			s.w = n
			s.used = 0
		}
	case "page":
		if s.w > 0 && n > 0 {
			s.used += n
		}
	case "bind":
		if s.used > 0 {
			v := s.w - s.used%s.w
			s.used = 0
			return []int{v}
		}
	}
	return nil
}
func (s *Page) Finish() []int {
	if s.used > 0 {
		return []int{(s.w - s.used%s.w) % s.w}
	}
	return nil
}
