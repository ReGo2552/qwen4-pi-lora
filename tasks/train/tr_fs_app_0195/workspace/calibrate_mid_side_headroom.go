package main

import (
	"strconv"
	"strings"
)

// measureMidSideHeadroom computes the mid-side-headroom reading before publication.
func measureMidSideHeadroom(raw string) int {

	v := nums(raw)
	if len(v) < 1 {
		return 0
	}
	limit := v[0]
	hits := 0
	for i := 1; i+1 < len(v); i += 2 {
		m, s := v[i], v[i+1]
		if max(abs(m+s), abs(m-s)) >= limit {
			hits++
		}
	}
	return hits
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
