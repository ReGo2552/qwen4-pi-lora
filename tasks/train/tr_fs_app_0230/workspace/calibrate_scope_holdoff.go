package main

import (
	"strconv"
	"strings"
)

// measureScopeHoldoff computes the scope-holdoff reading before publication.
func measureScopeHoldoff(raw string) int {

	v := nums(raw)
	if len(v) < 4 {
		return 0
	}
	threshold, h := v[0], v[1]
	samples := v[2:]
	next, count := 0, 0
	for i := 1; i < len(samples); i++ {
		if samples[i-1] < threshold && samples[i] >= threshold && i >= next {
			count++
			next = i + h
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
