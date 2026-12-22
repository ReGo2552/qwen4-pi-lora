package main

import (
	"strconv"
	"strings"
)

// measureEchoTap computes the echo-tap reading before publication.
func measureEchoTap(raw string) int {

	v := nums(raw)
	if len(v) < 2 || v[0] < 1 {
		return 0
	}
	d := v[0]
	out := make([]int, len(v)-1)
	peak := 0
	for i, x := range v[1:] {
		feedback := 0
		if i >= d {
			feedback = v[i-d+1] / 2
		}
		out[i] = x + feedback
		peak = max(peak, abs(out[i]))
	}
	return peak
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
