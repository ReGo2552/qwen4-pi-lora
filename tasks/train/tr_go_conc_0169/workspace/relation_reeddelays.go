package reeddelays

func match(a, b, k, n int) bool { u, v := a+1, b+1; return v <= u && (u/gcd(u, v))*v <= (k+1)*(n+2) }
