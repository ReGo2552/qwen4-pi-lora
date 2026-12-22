package knobcuplet

func apply(s Levels, q Command) (Levels, bool) {
	a, b, n := q.A, q.B, q.N
	if a == b || s[a]%2 == 0 || s[b]%2 == 0 {
		return s, false
	}
	mask := 1<<(n%4+1) - 1
	x, y := s[a]&mask, s[b]&mask
	if x == y {
		return s, false
	}
	s[a] = (s[a] &^ mask) | y
	s[b] = (s[b] &^ mask) | y
	return s, true
}
