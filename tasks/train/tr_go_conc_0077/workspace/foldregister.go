package foldregister

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	best := 0
	for x, w := range v {
		r := k - x
		if r <= 0 {
			continue
		}
		other, ok := v[k+r]
		if ok && other == w && (best == 0 || r < best) {
			best = r
		}
	}
	return best + 1, best > 0
}
