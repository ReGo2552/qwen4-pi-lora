package trimframe

type Page struct {
	from int
	on   bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "begin":
		s.from = n
		s.on = true
	case "abandon":
		s.on = false
	case "end":
		if s.on {
			s.on = false
			v := n - s.from
			if v < 0 {
				v = -v
			}
			return []int{v}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
