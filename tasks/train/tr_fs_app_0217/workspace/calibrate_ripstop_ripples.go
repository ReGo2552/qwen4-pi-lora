package main

import (
	"strconv"
	"strings"
)

// measureRipstopRipples computes the ripstop-ripples reading before publication.
func measureRipstopRipples(raw string) int {

	a := nums(raw)
	if len(a) < 6 || a[0] <= 0 || a[1] <= 0 {
		return 0
	}
	cell := func(n, d int) int {
		q := n / d
		if n%d > 0 {
			q++
		}
		return q
	}
	total := 0
	for i := 4; i+1 < len(a); i += 2 {
		total += abs(cell(a[i], a[0])-cell(a[i-2], a[0])) + abs(cell(a[i+1], a[1])-cell(a[i-1], a[1]))
	}
	return total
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
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
