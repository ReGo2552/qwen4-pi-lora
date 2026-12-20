package carbonstack

type Page struct{ sheets []int }

func (s *Page) Input(kind string, n int) []int {
	i := len(s.sheets) - 1
	switch kind {
	case "begin":
		s.sheets = append(s.sheets, 0)
	case "mark":
		if i >= 0 {
			s.sheets[i] += n
		}
	case "tear":
		if i >= 0 {
			s.sheets = s.sheets[:i]
		}
	case "lift":
		if i >= 0 {
			v := s.sheets[i]
			s.sheets = s.sheets[:i]
			if i > 0 {
				s.sheets[i-1] = v
			}
			return []int{v}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
