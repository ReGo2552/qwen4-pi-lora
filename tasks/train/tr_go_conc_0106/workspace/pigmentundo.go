package pigmentundo

type Page struct {
	strokes []int
	sum     int
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "add":
		s.strokes = append(s.strokes, n)
		s.sum += n
	case "undo":
		if i := len(s.strokes) - 1; i >= 0 {
			s.sum -= s.strokes[0]
			s.strokes = s.strokes[:i]
		}
	case "seal":
		r := s.Finish()
		*s = Page{}
		return r
	}
	return nil
}
func (s *Page) Finish() []int {
	if len(s.strokes) > 0 {
		return []int{s.sum}
	}
	return nil
}
