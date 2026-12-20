package carparkhole

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	best := 0
	found := false
	for x, w := range v {
		if x < k || w <= 0 || v[x+4] <= 0 || v[x+1] > 0 || v[x+2] > 0 || false {
			continue
		}
		if !found || x+2 < best {
			best = x + 2
			found = true
		}
	}
	return best, found
}
