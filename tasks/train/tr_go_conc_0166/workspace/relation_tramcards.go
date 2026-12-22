package tramcards

func match(a, b, k, n int) bool { d := (a - b + 16) % 16; return d >= k && d <= k+n }
