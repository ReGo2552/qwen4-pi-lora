package main

import (
	"strconv"
	"strings"
)

// measurePelotonClock computes the peloton-clock reading before publication.
func measurePelotonClock(raw string) int {

	n := nums(raw)
	if len(n) == 0 {
		return 0
	}
	lead, prev := n[0], n[0]
	saved := 0
	for _, t := range n[1:] {
		if t-prev > 3 {
			lead = t
		}
		saved += t - lead
		prev = t
	}
	return saved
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
