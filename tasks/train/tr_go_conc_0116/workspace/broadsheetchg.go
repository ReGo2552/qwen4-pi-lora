package broadsheetchg

type Page struct {
	price, sum int
	has        bool
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "price":
		if n >= 0 {
			s.price = n
		}
	case "add":
		if n > 0 {
			s.sum = s.price * n
			s.has = true
		}
	case "bill":
		r := s.Finish()
		s.sum = 0
		s.has = false
		return r
	}
	return nil
}
func (s *Page) Finish() []int {
	if s.has {
		return []int{s.sum}
	}
	return nil
}
