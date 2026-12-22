package main

import (
	"strconv"
	"strings"
)

// measureSpliceUpcross computes the splice-upcross reading before publication.
func measureSpliceUpcross(raw string) int {

	v := nums(raw)
	if len(v) < 3 {
		return -1
	}
	want := v[0]
	s := v[1:]
	best := -1
	for i := 1; i < len(s); i++ {
		if s[i-1] < 0 && s[i] >= 0 {
			if best < 0 || abs(i-want) < abs(best-want) {
				best = i
			}
		}
	}
	return best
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
