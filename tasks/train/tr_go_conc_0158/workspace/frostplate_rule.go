package frostplate

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	d := []vector{{0, 1}, {1, 1}, {1, 0}, {1, -1}}[g%4]
	if c >= near(-d[0], -d[1]) && c >= near(d[0], d[1]) {
		return c
	}
	return 0
}
