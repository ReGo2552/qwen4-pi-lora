package main

import (
	"strconv"
	"strings"
)

// measureTeaSweep computes the tea-sweep reading before publication.
func measureTeaSweep(raw string) int {

	v := nums(raw)
	if len(v) < 1 || v[0] < 2 || v[0] > 100 {
		return 0
	}
	n := v[0]
	cups := make([]int, n)
	for i, strength := range v[1:] {
		q := i % (2 * n)
		if q >= n {
			q = 2*n - 1 - q
		}
		cups[q] += strength
	}
	lo, hi := cups[0], cups[0]
	for _, c := range cups {
		lo = min(lo, c)
		hi = max(hi, c)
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
