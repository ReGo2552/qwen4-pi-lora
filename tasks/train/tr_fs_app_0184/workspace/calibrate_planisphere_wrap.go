package main

import (
	"strconv"
	"strings"
)

// measurePlanisphereWrap computes the planisphere-wrap reading before publication.
func measurePlanisphereWrap(raw string) int {

	v := nums(raw)
	total := 0
	for i := 1; i < len(v); i++ {
		d := ((v[i]-v[i-1])%360 + 360) % 360
		if d >= 180 {
			d -= 360
		}
		total += d
	}
	return total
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
