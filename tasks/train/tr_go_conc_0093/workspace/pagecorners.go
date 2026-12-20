package pagecorners

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	a, aa := v[k-1]
	b, bb := v[k]
	c, cc := v[k+1]
	if !aa || !bb || !cc {
		return 0, false
	}
	if !((a < b && c < b) || (a > b && c > b)) {
		return 0, false
	}
	return a - b + c, true
}
