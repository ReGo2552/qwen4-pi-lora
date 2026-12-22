package loadslip

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || s[a] == s[b] || s[a]%n != s[b]%n {
		return s, false
	}
	s[a], s[b] = s[b], s[a]
	return s, true
}
