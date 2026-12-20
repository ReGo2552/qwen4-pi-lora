package punchstrip

type Page struct{ digits []int }

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "key":
		if n >= 0 && n <= 9 {
			s.digits = append(s.digits, n)
		}
	case "rub":
		if len(s.digits) > 0 {
			s.digits = s.digits[:len(s.digits)-1]
		}
	case "copy":
		if l := len(s.digits); l > 0 {
			s.digits = append(s.digits, s.digits[0])
		}
	case "stamp":
		r := s.Finish()
		s.digits = nil
		return r
	}
	return nil
}
func (s *Page) Finish() []int { return append([]int(nil), s.digits...) }
