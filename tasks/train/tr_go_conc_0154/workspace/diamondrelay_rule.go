package diamondrelay

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	if g == 0 {
		return 0
	}
	m := near(-1, 0)
	for _, d := range cross {
		m = min(m, near(d[0], d[1]))
	}
	return min(c, m+g%3)
}
