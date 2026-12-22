package paperweir

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	dx := 1
	if (row+tick)%2 == 0 {
		dx = -1
	}
	r := c
	if c >= near(0, dx)+2 {
		r--
	}
	if near(0, dx) >= c+2 {
		r++
	}
	return r
}
