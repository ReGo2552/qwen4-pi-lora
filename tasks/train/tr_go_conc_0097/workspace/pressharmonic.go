package pressharmonic

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	best := 0
	for x, w := range v {
		if x <= 0 {
			continue
		}
		z, ok := v[2*x]
		if ok && w-z == k && (best == 0 || x < best) {
			best = x
		}
	}
	return best, best != 0
}
