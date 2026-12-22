package sandparcel

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	n := c
	if c >= 4 {
		n -= 3
	}
	for _, d := range cross {
		if near(d[0], d[1]) >= 4 {
			n++
		}
	}
	return n
}
