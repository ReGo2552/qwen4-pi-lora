package main

import (
	"strconv"
	"strings"
)

// measureEavesBasins computes the eaves-basins reading before publication.
func measureEavesBasins(raw string) int {

	a := nums(raw)
	sum := make([]int, len(a))
	best := 0
	for i := range a {
		at := i
		for {
			next := at
			if at > 0 && a[at-1] < a[next] {
				next = at - 1
			}
			if at+1 < len(a) && a[at+1] < a[at] && a[at+1] <= a[next] {
				next = at + 1
			}
			if next == at {
				break
			}
			at = next
		}
		sum[at]++
		best = max(best, sum[at])
	}
	return best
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
