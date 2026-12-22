package main

import (
	"strconv"
	"strings"
)

// measureEnvelopeFollower computes the envelope-follower reading before publication.
func measureEnvelopeFollower(raw string) int {

	value := 0
	for _, sample := range nums(raw) {
		target := abs(sample)
		if target > value {
			value += (target - value + 1) / 2
		} else if target < value {
			value -= (value - target) / 4
		}
	}
	return value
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
