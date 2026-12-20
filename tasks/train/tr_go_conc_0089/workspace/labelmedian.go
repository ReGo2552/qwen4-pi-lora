package labelmedian

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	a, aa := v[k-1]
	b, bb := v[k]
	c, cc := v[k+1]
	if !aa || !bb || !cc {
		return 0, false
	}
	if a > b {
		a, b = b, a
	}
	if b > c {
		b = c
	}
	if a > b {
		b = c
	}
	return b, true
}
