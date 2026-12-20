package loomdivisor

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	if k < 1 {
		return 0, false
	}
	n, g := 0, 0
	for _, w := range v {
		if w <= 0 {
			continue
		}
		n++
		a, b := g, w
		for b != 0 {
			a, b = b, a%b
		}
		g = a
	}
	return g, n > k
}
