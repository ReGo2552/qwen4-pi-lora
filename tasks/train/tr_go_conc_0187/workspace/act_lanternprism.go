package lanternprism

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || s[a] != 0 || s[b] == 0 {
		return s, false
	}
	orig := s[b]
	s[a] = orig % n
	s[b] = orig / n
	return s, true
}
