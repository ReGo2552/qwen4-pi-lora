package main

import (
	"strconv"
	"strings"
)

// measureSharedExposure computes the shared-exposure reading before publication.
func measureSharedExposure(raw string) int {

	a := nums(raw)
	top, index := -1, -1
	for i := 0; i+3 < len(a); i += 4 {
		r, g, b, e := a[i], a[i+1], a[i+2], a[i+3]
		if min(r, g, b) < 0 || max(r, g, b) > 255 || e < -6 || e > 6 {
			continue
		}
		mantissa := 54*r + 183*g + 19*b
		luma := mantissa
		if luma > top {
			top, index = luma, i/4
		}
	}
	return index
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
