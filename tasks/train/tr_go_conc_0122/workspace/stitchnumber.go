package stitchnumber

type Page struct {
	axis  int
	valid bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "mirror":
		s.axis = n
		s.valid = true
	case "flip":
		if s.valid {
			s.axis = n - s.axis
		}
	case "pos":
		if s.valid {
			return []int{2*s.axis - n}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
