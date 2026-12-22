package knitpacket

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a >= b {
		return s, false
	}
	lo, hi := s[a], s[a]
	for k := a; k < b; k++ {
		lo = min(lo, s[k])
		hi = max(hi, s[k])
	}
	if hi-lo < n {
		return s, false
	}
	for a < b {
		s[a], s[b] = s[b], s[a]
		a++
		b--
	}
	return s, true
}
