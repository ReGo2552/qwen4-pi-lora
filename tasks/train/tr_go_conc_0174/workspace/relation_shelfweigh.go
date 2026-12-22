package shelfweigh

func match(a, b, k, n int) bool { d := a*(k+1) - b*(n+1); return d >= -3 && d <= 3 }
