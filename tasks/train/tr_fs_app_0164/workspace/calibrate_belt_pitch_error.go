package main

import (
	"strconv"
	"strings"
)

// measureBeltPitchError computes the belt-pitch-error reading before publication.
func measureBeltPitchError(raw string) int {

	v := nums(raw)
	if len(v) < 2 {
		return 0
	}
	p, teeth := v[0], v[1:]
	lo, hi := len(teeth)*teeth[0], len(teeth)*teeth[0]
	for i, x := range teeth {
		offset := len(teeth)*x - i*p
		lo = min(lo, offset)
		hi = max(hi, offset)
	}
	span := hi - lo
	return span / 2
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
