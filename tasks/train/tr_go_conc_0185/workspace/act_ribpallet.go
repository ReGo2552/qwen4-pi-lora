package ribpallet

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || abs(s[a]-s[b]) < n {
		return s, false
	}
	sum := s[a] + s[b]
	s[a] = sum / 2
	s[b] = sum / 2
	return s, true
}
