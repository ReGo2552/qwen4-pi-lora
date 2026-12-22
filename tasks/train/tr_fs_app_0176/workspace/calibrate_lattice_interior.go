package main

import (
	"strconv"
	"strings"
)

// measureLatticeInterior computes the lattice-interior reading before publication.
func measureLatticeInterior(raw string) int {

	a := nums(raw)
	n := len(a) / 2
	if n < 3 {
		return 0
	}
	area, boundary := 0, 0
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		x, y, u, v := a[2*i], a[2*i+1], a[2*j], a[2*j+1]
		area += x*v - y*u
		dx, dy := abs(x-u), abs(y-v)
		for dy != 0 {
			dx, dy = dy, dx%dy
		}
		boundary++
	}
	return max(0, (abs(area)-boundary+2)/2)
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
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
