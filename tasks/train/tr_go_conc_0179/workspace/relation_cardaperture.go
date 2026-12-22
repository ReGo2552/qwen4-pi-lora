package cardaperture

func match(a, b, k, n int) bool {
	dx := abs((a & 3) - (b & 3))
	dy := abs(a/4 - b/4)
	return max(dx, dy) == k%7 && (n%2 == 0 || b/4 > a/4)
}
