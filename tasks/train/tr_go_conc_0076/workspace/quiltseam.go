package quiltseam

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	h, ok := v[k]
	if !ok {
		return 0, false
	}
	l, r := k, k
	for {
		w, exists := v[l-1]
		if !exists {
			return 0, false
		}
		if w != h {
			break
		}
		l--
	}
	for {
		w, exists := v[r+1]
		if !exists {
			return 0, false
		}
		if w != h {
			break
		}
		r++
	}
	return r - l, true
}
