package risofold

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	a, b := v[k], v[k+1]
	if a == 0 || b == 0 || (a > 0) == (b > 0) {
		return 0, false
	}
	if a < 0 {
		a = -a
	}
	if b < 0 {
		b = -b
	}
	return b - a, true
}
