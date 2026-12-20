package exposurepair

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	h, ok := v[k]
	if !ok {
		return 0, false
	}
	best := 0
	for x, w := range v {
		if x > k && w == h && (best == 0 || x-k < best) {
			best = x - k
		}
	}
	return best, best > 0
}
