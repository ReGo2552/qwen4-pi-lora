package inkcontour

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	found := false
	lo, hi, count := 0, 0, 0
	for x, w := range v {
		if w != k {
			continue
		}
		if !found || x < lo {
			lo = x
		}
		if !found || x > hi {
			hi = x
		}
		found = true
		count++
	}
	gaps := hi - lo - count
	return gaps, found && gaps > 0
}
