package tracedust

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	if g <= 2 {
		return 0
	}
	if g >= 7 || c != 0 {
		return 1
	}
	for _, d := range around {
		if near(d[0], d[1]) != 0 {
			return 1
		}
	}
	return 0
}
