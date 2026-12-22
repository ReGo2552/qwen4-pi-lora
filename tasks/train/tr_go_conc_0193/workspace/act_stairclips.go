package stairclips

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if b-a < 2 || s[a] < n || s[b] < n {
		return s, false
	}
	for k := a + 2; k < b; k++ {
		if s[k] != s[a+1] {
			return s, false
		}
	}
	s[a] -= n
	s[b] -= n
	return s, true
}
