package proofsieve

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	for x := k; ; x++ {
		w, ok := v[x]
		if !ok || w < 0 {
			return 0, false
		}
		if w >= 0 {
			return x, true
		}
	}
}
