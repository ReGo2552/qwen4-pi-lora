package main

import (
	"strconv"
	"strings"
)

// measurePrismOrders computes the prism-orders reading before publication.
func measurePrismOrders(raw string) int {

	v := nums(raw)
	if len(v) != 5 {
		return 0
	}
	k, a, b, c, d := v[0], v[1], v[2], v[3], v[4]
	if a < 1 || c < 1 || k < 1 {
		return 0
	}
	count := 0
	for m := 1; m <= k/min(a, c); m++ {
		inA := m*a <= k && k <= m*b
		inB := m*c <= k && k <= m*d
		if inA {
			count++
		}
		if inB {
			count++
		}
	}
	return count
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
