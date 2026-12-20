package badgeconsensus

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	if k <= 0 || len(v) < k {
		return 0, false
	}
	freq := map[int]int{}
	for _, w := range v {
		freq[w]++
	}
	for w, n := range freq {
		if n*2 >= len(v) {
			return w, true
		}
	}
	return 0, false
}
