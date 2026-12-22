package main

import (
	"strconv"
	"strings"
)

// measureWarpTakeUp computes the warp-take-up reading before publication.
func measureWarpTakeUp(raw string) int {

	a := nums(raw)
	used, lost := 0, 0
	for i := 0; i+1 < len(a); i += 2 {
		w, p := a[i], a[i+1]
		if w <= 0 || p < w {
			continue
		}
		used += w
		lost += p - w
	}
	if used == 0 {
		return 0
	}
	return 1000 * lost / used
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
