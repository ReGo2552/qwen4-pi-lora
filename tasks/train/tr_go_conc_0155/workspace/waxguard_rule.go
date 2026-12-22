package waxguard

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	sum, n := c, 1
	for _, d := range cross {
		q := near(d[0], d[1])
		if q <= g {
			sum += q
			n++
		}
	}
	return sum / n
}
