package restrail

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || s[b] == 0 || s[a] <= s[b] {
		return s, false
	}
	v := s[a] / n * n
	if v == s[a] {
		return s, false
	}
	s[a] = v
	return s, true
}
