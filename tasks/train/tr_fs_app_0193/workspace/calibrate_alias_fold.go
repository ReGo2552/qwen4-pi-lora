package main

import (
	"strconv"
	"strings"
)

// measureAliasFold computes the alias-fold reading before publication.
func measureAliasFold(raw string) int {

	v := nums(raw)
	if len(v) < 1 || v[0] <= 0 {
		return 0
	}
	fs := v[0]
	sum := 0
	for _, f := range v[1:] {
		r := ((f % fs) + fs) % fs
		sum += r
	}
	return sum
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
