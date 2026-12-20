package threadresidue

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	if k < 1 {
		return 0, false
	}
	seen := map[int]bool{}
	for _, w := range v {
		seen[(w%k+k)%k] = true
	}
	if len(seen) < k-2 {
		return 0, false
	}
	for r := 0; r < k; r++ {
		if !seen[r] {
			return r, true
		}
	}
	return 0, false
}
