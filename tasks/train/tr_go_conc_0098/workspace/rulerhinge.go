package rulerhinge

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	if k <= 0 {
		return 0, false
	}
	sum := 0
	for i := 0; i < k; i++ {
		w, ok := v[i]
		if !ok || w <= 0 {
			return 0, false
		}
		sum++
	}
	return sum, true
}
