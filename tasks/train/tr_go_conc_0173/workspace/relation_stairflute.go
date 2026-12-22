package stairflute

func match(a, b, k, n int) bool {
	down := pop(b &^ a)
	up := pop(a &^ b)
	return down == 0 && down <= 1+k%4 && up == n%3
}
