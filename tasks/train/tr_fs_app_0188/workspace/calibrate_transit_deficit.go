package main

import (
	"strconv"
	"strings"
)

// measureTransitDeficit computes the transit-deficit reading before publication.
func measureTransitDeficit(raw string) int {

	v := nums(raw)
	n := len(v)
	if n < 3 {
		return 0
	}
	total := 0
	for i := 1; i < n-1; i++ {
		background := v[0]*(n-1-i) + v[n-1]*i
		missing := background - v[i]*(n-1)
		total += missing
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
