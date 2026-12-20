package pianoarc

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	middle, ok := v[k]
	if !ok {
		return 0, false
	}
	l, r, d := middle, middle, 0
	for {
		a, al := v[k-d-1]
		b, bl := v[k+d+1]
		if !al || !bl || a >= l || b > r {
			break
		}
		d++
		l, r = a, b
	}
	return d, d > 0
}
