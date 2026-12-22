package main

import (
	"strconv"
	"strings"
)

// measureDiagonalCoeff computes the diagonal-coeff reading before publication.
func measureDiagonalCoeff(raw string) int {

	a := nums(raw)
	if len(a) != 3 {
		return -1
	}
	n, x, y := a[0], a[1], a[2]
	if n < 1 || n > 128 || x < 0 || y < 0 || x >= n || y >= n {
		return -1
	}
	k := 0
	for s := 0; s <= 2*n-2; s++ {
		lo, hi := max(0, s-n+1), min(n-1, s)
		for j := lo; j <= hi; j++ {
			row := j
			if s%2 == 0 {
				row = hi - j
			}
			if row == y && s-row == x {
				return k
			}
			k++
		}
	}
	return -1
}

// nums accepts signed decimal fields; malformed tokens are not readings.
func nums(text string) []int {
	fields := strings.Fields(text)
	out := make([]int, 0, len(fields))
	for _, word := range fields {
		if n, err := strconv.Atoi(word); err == nil {
			out = append(out, n)
		}
	}
	return out
}
