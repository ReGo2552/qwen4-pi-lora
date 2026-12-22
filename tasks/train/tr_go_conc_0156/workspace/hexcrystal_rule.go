package hexcrystal

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	s := -1
	if row%2 == 0 {
		s = 1
	}
	hits := (near(0, -1) & 1) + (near(0, 1) & 1) + (near(-1, 0) & 1) + (near(1, 0) & 1) + (near(-1, s) & 1) + (near(1, s) & 1)
	if g%2 == 1 {
		r := c & 1
		if hits == 2 {
			r ^= 1
		}
		return r
	}
	if hits == 1 || hits == 4 {
		return 1
	}
	return 0
}
