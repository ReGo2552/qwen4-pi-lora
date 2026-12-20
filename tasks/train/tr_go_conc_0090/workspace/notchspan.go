package notchspan

// query returns false while this edition does not contain a complete answer.
func query(v map[int]int, k int) (int, bool) {

	largest := 0
	for x, w := range v {
		if w != k {
			continue
		}
		next := 0
		for y, u := range v {
			if u == k && y > x && (next == 0 || y-x > next) {
				next = y - x
			}
		}
		if next > largest {
			largest = next
		}
	}
	return largest, largest > 0
}
