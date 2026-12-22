package facetstrip

func match(a, b, k, n int) bool {
	dx := []int{1, 0, 1, -1}[k%4]
	dy := []int{0, 1, 1, 1}[k%4]
	for s := 1; s <= n+1; s++ {
		if a%4+s*dx == b%4 && a/4-s*dy == b/4 {
			return true
		}
	}
	return false
}
