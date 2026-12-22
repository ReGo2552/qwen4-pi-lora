package main

import (
	"strconv"
	"strings"
)

// measureRidgeSaddle computes the ridge-saddle reading before publication.
func measureRidgeSaddle(raw string) int {

	v := nums(raw)
	if len(v) < 3 {
		return -1
	}
	a, b := v[0], v[1]
	h := v[2:]
	if a < 0 || b < 0 || a >= len(h) || b >= len(h) {
		return -1
	}
	if a > b {
		a, b = b, a
	}
	level := h[a]
	for i := a + 1; i < b; i++ {
		level = min(level, h[i])
	}
	return level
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
