package tubecollar

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a >= b || n > b-a {
		return s, false
	}
	for k := a; k < b; k++ {
		if s[k] > s[k+1] {
			return s, false
		}
	}
	orig := s
	for k := a; k <= b; k++ {
		s[a+(k-a+1)%(b-a+1)] = orig[k]
	}
	return s, true
}
