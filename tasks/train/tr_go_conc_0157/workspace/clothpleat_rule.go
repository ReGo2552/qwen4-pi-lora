package clothpleat

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	d := []vector{{0, 1}, {1, 1}, {1, 0}, {1, -1}}[g&3]
	return min(15, abs(near(d[0], d[1])+near(-d[0], -d[1])-c))
}
