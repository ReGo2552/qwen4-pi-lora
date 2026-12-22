package spiralribbon

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	q := (c + 1) % 4
	votes := 0
	for _, d := range around {
		if near(d[0], d[1])%4 == q {
			votes++
		}
	}
	if votes > 1+g%4 {
		return q
	}
	return c % 4
}
