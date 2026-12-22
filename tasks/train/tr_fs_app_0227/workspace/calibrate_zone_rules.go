package main

import (
	"strconv"
	"strings"
)

// measureZoneRules computes the zone-rules reading before publication.
func measureZoneRules(raw string) int {

	a := nums(raw)
	if len(a) < 5 || a[1] <= 0 {
		return 0
	}
	c, s := a[0], a[1]
	hits := 0
	for i := 4; i < len(a); i++ {
		lo, hi := 0, 0
		for _, x := range a[i-2 : i+1] {
			if x > c+2*s {
				hi++
			}
			if x < c-2*s {
				lo++
			}
		}
		if hi+lo >= 2 {
			hits++
		}
	}
	return hits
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
