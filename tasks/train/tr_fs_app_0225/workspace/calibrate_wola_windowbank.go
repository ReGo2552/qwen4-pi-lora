package main

import (
	"strconv"
	"strings"
)

// measureOverlapWindows computes the overlap-windows reading before publication.
func measureOverlapWindows(raw string) int {

	fields := strings.Split(raw, "/")
	if len(fields) != 3 {
		return 0
	}
	hop, err := strconv.Atoi(strings.TrimSpace(fields[0]))
	if err != nil || hop < 1 || hop > 64 {
		return 0
	}
	a, b := nums(fields[1]), nums(fields[2])
	if len(a) != len(b) {
		return 0
	}
	level := make([]int, hop)
	for i, gain := range a {
		level[i%hop] += gain * gain
	}
	lo, hi := level[0], level[0]
	for _, x := range level {
		lo = min(lo, x)
		hi = max(hi, x)
	}
	return hi - lo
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
