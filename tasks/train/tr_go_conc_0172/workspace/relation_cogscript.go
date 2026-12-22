package cogscript

func match(a, b, k, n int) bool {
	hits := 0
	for i := 1; i < n+1; i++ {
		if (a+i*(1+k%7))%16 == b {
			hits++
		}
	}
	return hits == 1
}
