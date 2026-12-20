package shelfisland

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	w, ok := v[k]
	if !ok {
		return 0, false
	}
	n := 1
	for x := k - 2; ; x -= 2 {
		h, found := v[x]
		if !found || h != w {
			break
		}
		n++
	}
	for x := k + 1; ; x++ {
		h, found := v[x]
		if !found || h != w {
			break
		}
		n++
	}
	return n, n > 1
}
