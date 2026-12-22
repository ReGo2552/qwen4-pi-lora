package ripplecane

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	empty := false
	for k := a; ; k = (k + 1) % 6 {
		if s[k] != 0 {
			empty = true
		}
		if k == b {
			break
		}
	}
	if !empty {
		return s, false
	}
	for k := a; ; k = (k + 1) % 6 {
		s[k] = (s[k] + n) % 16
		if k == b {
			break
		}
	}
	return s, true
}
