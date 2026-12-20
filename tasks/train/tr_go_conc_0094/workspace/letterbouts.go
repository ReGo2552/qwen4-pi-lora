package letterbouts

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	n := 0
	for x, w := range v {
		before, ok := v[x-1]
		if (ok || before == 0) && w == k && before != k {
			n++
		}
	}
	return n, n > 0
}
