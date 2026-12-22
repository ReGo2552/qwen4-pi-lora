package main

import (
	"strconv"
	"strings"
)

// measureTangentFaces computes the tangent-faces reading before publication.
func measureTangentFaces(raw string) int {

	a := nums(raw)
	if len(a) < 4 {
		return 0
	}
	bestX, bestY := 0, 0
	visible := 0
	for i := 2; i+1 < len(a); i += 2 {
		dx, dy := a[i]-a[0], a[i+1]-a[1]
		if dx <= 0 {
			continue
		}
		if bestX == 0 || dy*bestX >= bestY*dx {
			visible++
			bestY, bestX = dy, dx
		}
	}
	return visible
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
