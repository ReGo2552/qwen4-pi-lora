package cuecounterpoint

type Page struct{ left, right []int }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "left":
		s.left = append(s.left, n)
	case "right":
		s.right = append(s.right, n)
	case "skipL":
		if len(s.left) > 0 {
			s.left = s.left[1:]
		}
	default:
		return nil
	}
	if len(s.left) > 0 && len(s.right) > 0 {
		v := s.right[0] - s.left[len(s.left)-1]
		s.left = s.left[1:]
		s.right = s.right[1:]
		return []int{v}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
