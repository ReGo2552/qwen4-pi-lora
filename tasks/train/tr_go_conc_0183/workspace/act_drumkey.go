package drumkey

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || s[a]%2 != s[b]%2 {
		return s, false
	}
	s[a] = (s[a] + n) % 16
	s[b] = (s[b] + 32 - n) % 16
	return s, true
}
