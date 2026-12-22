package cupdither

func match(a, b, k, n int) bool { return pop(a&b) == k%5 && pop(a&^b) >= n%4 }
