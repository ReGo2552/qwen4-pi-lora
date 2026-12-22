package fontstacks

func match(a, b, k, n int) bool {
	s := k % 4
	rot := ((a << s) | (a >> (4 - s))) & 15
	return pop(rot|b) <= n%5
}
