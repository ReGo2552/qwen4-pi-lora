package hollowcup

func match(a, b, k, n int) bool { return (b&3)-(a&3) >= k%3 && (a>>2)-(b>>2) >= n%3 }
