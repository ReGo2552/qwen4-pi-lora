package plankbender

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if b-a < 2 {
		return s, false
	}
	m := a + 1
	for k := a + 1; k < b; k++ {
		if s[k] < min(s[a], s[b]) || s[k] > max(s[a], s[b]) {
			return s, false
		}
		if s[k] <= s[m] {
			m = k
		}
	}
	s[m] = min(15, s[m]+n)
	return s, true
}
