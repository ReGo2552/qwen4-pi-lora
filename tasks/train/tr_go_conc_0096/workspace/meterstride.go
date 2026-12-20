package meterstride

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	first := 0
	found := false
	for x, w := range v {
		if x < k {
			continue
		}
		b, ok := v[x+1]
		if (ok || b == 0) && b == w && (!found || x < first) {
			first = x
			found = true
		}
	}
	return first, found
}
