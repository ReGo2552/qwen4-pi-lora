package wirepulse

func transform(c, g, tick, row, col int, near func(int, int) int) int {
	switch c {
	case 1:
		h := 0
		for _, d := range around {
			if near(d[0], d[1]) == 2 {
				h++
			}
		}
		if h == 2 {
			return 2
		}
		return 1
	case 2:
		return 3
	case 3:
		return 1
	}
	return 0
}
