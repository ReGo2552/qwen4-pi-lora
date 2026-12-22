package lensweave

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	l, r, u, d := near(0, -1), near(0, 1), near(-1, 0), near(1, 0)
	a, b := abs(l-r), abs(u-d)
	if a > b || (a == b && tick%2 == 0) {
		return (c + l + r) / 3
	}
	return (c + u + d) / 3
}
