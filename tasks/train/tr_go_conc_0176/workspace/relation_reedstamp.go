package reedstamp

func match(a, b, k, n int) bool {
	hi, lo := a/4, a%4
	return b/4 == (hi+lo+k)%4 && b%4 == (abs(hi-lo)+k)%4
}
