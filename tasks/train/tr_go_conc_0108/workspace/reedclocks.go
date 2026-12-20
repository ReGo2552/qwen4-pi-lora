package reedclocks

type Page struct {
	when map[int]int
	time int
}

func (s *Page) Input(kind string, n int) []int {
	switch kind {
	case "open":
		if s.when == nil {
			s.when = map[int]int{}
		}
		if _, ok := s.when[n]; !ok || s.time > 0 {
			s.when[n] = s.time
		}
	case "beat":
		if n > 0 {
			s.time += n
		}
	case "close":
		if t, ok := s.when[n]; ok {
			delete(s.when, n)
			return []int{s.time - t}
		}
	}
	return nil
}
func (s *Page) Finish() []int { return nil }
