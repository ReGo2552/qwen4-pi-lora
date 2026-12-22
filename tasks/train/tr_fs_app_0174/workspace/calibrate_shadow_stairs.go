package main

import (
	"strconv"
	"strings"
)

// measureShadowStairs computes the shadow-stairs reading before publication.
func measureShadowStairs(raw string) int {

	a := nums(raw)
	envelope := 0
	total := 0
	for _, height := range a {
		envelope = max(0, envelope-1)
		total += max(0, envelope-height)
		envelope = height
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
