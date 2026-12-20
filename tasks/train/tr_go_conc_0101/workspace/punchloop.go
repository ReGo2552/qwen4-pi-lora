package punchloop

type Page struct {
	active  bool
	start   int
	head    int
	hasHead bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "open":
		s.active = true
		s.start = n
		s.hasHead = false
	case "head":
		if s.active {
			s.head = n
			s.hasHead = true
		}
	case "cut":
		if s.active {
			s.active = false
			if n >= s.start {
				return []int{n - s.start}
			}
		}
	}
	return nil
}
func (s *Page) Finish() []int {
	if s.active && s.hasHead && s.head >= s.start {
		return []int{s.head}
	}
	return nil
}
