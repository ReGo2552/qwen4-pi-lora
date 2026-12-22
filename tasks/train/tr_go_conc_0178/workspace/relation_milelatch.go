package milelatch

func match(a, b, k, n int) bool {
	length := (b - a + 16) % 16
	return (k-a+16)%16 <= length && (n-a+16)%16 >= length
}
