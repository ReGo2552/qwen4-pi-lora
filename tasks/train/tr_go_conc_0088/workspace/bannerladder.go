package bannerladder

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	start, ok := v[k]
	if !ok {
		return 0, false
	}
	last := start
	for x := k + 1; ; x++ {
		n, hit := v[x]
		if !hit {
			return 0, false
		}
		if n <= last {
			return last, last > start
		}
		last = n
	}
}
