package mirrorlabel

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	label, exists := v[k]
	if !exists {
		return 0, false
	}
	best, d, found := 0, 0, false
	for x, w := range v {
		if x == k || w != label {
			continue
		}
		gap := x - k
		if gap < 0 {
			gap = -gap
		}
		if !found || gap < d || (gap == d && x > best) {
			best, d, found = x, gap, true
		}
	}
	return best, found
}
