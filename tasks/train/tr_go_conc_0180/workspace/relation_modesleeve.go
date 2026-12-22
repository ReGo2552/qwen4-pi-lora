package modesleeve

func match(a, b, k, n int) bool { d := a + 1; return b%d == k%d && b/d > n%4 }
