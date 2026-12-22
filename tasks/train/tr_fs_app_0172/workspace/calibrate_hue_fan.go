package main

import (
	"sort"
	"strconv"
	"strings"
)

// measureHueFan computes the hue-fan reading before publication.
func measureHueFan(raw string) int {

	a := nums(raw)
	if len(a) < 2 {
		return 0
	}
	for k, v := range a {
		a[k] = (v%360 + 360) % 360
	}
	sort.Ints(a)
	gap := 0
	for k := 1; k < len(a); k++ {
		gap = max(gap, a[k]-a[k-1])
	}
	return 360 - gap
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
