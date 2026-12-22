package main

import (
	"strconv"
	"strings"
)

// measureRainCompass computes the rain-compass reading before publication.
func measureRainCompass(raw string) int {

	v := nums(raw)
	if len(v) != 9 {
		return 0
	}
	best, run := 0, 0
	for i := 0; i < 8; i++ {
		if v[1+i%8] >= v[0] {
			run = min(8, run+1)
			best = max(best, run)
		} else {
			run = 0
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
