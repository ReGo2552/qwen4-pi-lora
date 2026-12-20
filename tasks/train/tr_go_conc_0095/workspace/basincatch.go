package basincatch

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	a, ok := v[k-1]
	b, m := v[k]
	c, n := v[k+1]
	if !ok || !m || !n {
		return 0, false
	}
	if c > a {
		a = c
	}
	return a - b, a > b
}
