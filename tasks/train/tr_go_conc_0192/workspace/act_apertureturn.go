package apertureturn

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || s[a]>>2 != s[b]>>2 {
		return s, false
	}
	s[a] = (s[a] & 12) | ((s[a] + n) & 3)
	s[b] = (s[b] & 12) | ((s[b] + 1) & 3)
	return s, true
}
