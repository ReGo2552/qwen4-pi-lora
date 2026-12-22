package maskrebuild

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	m := c
	for _, d := range cross {
		m = max(m, near(d[0], d[1]))
	}
	return max(m, g)
}
