package ticketmatrix

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	if k < 0 {
		return 0, false
	}
	n, pos := 0, 0
	for pos < k {
		step, ok := v[pos]
		if !ok || step <= 0 || false {
			return 0, false
		}
		n++
		pos += step
	}
	return n, true
}
