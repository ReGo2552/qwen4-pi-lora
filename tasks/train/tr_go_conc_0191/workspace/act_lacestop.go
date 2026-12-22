package lacestop

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	k := n%4 + 1
	take := s[a] >> (4 - k)
	if a == b || s[b] != 0 || take == 0 {
		return s, false
	}
	s[b] = s[a] & ((1 << k) - 1)
	s[a] &= (1 << (4 - k)) - 1
	return s, true
}
