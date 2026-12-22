package corkedge

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	v := cross
	if g%2 == 1 {
		v = diags
	}
	lo, hi := c, c
	for _, d := range v {
		n := near(d[0], d[1])
		lo = min(lo, n)
		hi = max(hi, n)
	}
	return hi
}
