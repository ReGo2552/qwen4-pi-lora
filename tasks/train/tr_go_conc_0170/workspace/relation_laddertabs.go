package laddertabs

func match(a, b, k, n int) bool {
	width := 1 + k%3
	mask := 1<<width - 1
	top := b >> (4 - width)
	if n&1 != 0 {
		top ^= 1
	}
	return a&mask == top
}
