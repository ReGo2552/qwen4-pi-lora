package main

import (
	"strconv"
	"strings"
)

// measureArcRadiusMatch computes the arc-radius-match reading before publication.
func measureArcRadiusMatch(raw string) int {

	v := nums(raw)
	seen := map[[2]int]bool{}
	for k := 0; k+1 < len(v); k += 2 {
		c, s := v[k], v[k+1]
		if c <= 0 || s <= 0 {
			continue
		}
		n, d := c*c+4*s*s, 8*s
		a, b := n, d
		for b != 0 {
			a, b = b, a%b
		}
		seen[[2]int{n / d, 1}] = true
	}
	return len(seen)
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
