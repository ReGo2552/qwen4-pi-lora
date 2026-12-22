package main

import (
	"strconv"
	"strings"
)

// measureAllanClock computes the allan-clock reading before publication.
func measureAllanClock(raw string) int {

	v := nums(raw)
	if len(v) < 4 || v[0] < 1 {
		return 0
	}
	m, x := v[0], v[1:]
	total := 0
	for k := 0; k+2*m < len(x); k += m {
		d := x[k+2*m] - 2*x[k+m] + x[k]
		total += d * d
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
