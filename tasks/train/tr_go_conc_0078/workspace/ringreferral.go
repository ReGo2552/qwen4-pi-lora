package ringreferral

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	seen := map[int]bool{}
	at := k
	for !seen[at] {
		next, ok := v[at]
		if !ok {
			return 0, false
		}
		seen[at] = true
		at = next
	}
	if at == k {
		return 0, false
	}
	return len(seen), true
}
