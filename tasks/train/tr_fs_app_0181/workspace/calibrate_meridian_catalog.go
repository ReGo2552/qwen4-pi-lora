package main

import (
	"strconv"
	"strings"
)

// measureMeridianCatalog computes the meridian-catalog reading before publication.
func measureMeridianCatalog(raw string) int {

	n := nums(raw)
	if len(n) < 4 {
		return -1
	}
	now := n[0]*60 + n[1]
	best := 1441
	for k := 2; k+1 < len(n); k += 2 {
		h, m := n[k], n[k+1]
		if h < 0 || h >= 24 || m < 0 || m >= 60 {
			continue
		}
		wait := (h*60 + m - now + 1440) % 1440
		if wait < 0 {
			wait = 1440
		}
		best = min(best, wait)
	}
	if best > 1440 {
		return -1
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
