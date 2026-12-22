package cliffposter

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	v := []int{c, near(-1, 0), near(1, 0), near(0, -1), near(0, 1)}
	order(v)
	if v[4]-v[0] >= g {
		return c
	}
	return (v[1] + v[2] + v[3]) / 3
}
