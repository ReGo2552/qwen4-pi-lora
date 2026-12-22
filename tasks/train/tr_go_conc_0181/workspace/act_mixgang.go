package mixgang

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || s[a]-s[b] < n {
		return s, false
	}
	s[a] -= n
	s[b] += n
	return s, true
}
