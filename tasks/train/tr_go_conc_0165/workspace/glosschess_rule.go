package glosschess

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	if (row+col+tick)%2 != 0 {
		return c
	}
	d := vector{0, 1}
	if g%2 == 1 {
		d = vector{1, 0}
	}
	v := []int{near(-d[0], -d[1]), c, near(d[0], d[1])}
	order(v)
	return v[0]
}
