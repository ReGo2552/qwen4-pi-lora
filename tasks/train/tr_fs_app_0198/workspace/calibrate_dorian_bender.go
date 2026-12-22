package main

import (
	"strconv"
	"strings"
)

// measureDorianBender computes the dorian-bender reading before publication.
func measureDorianBender(raw string) int {

	steps := []int{0, 200, 300, 500, 700, 900, 1000}
	total := 0
	for _, rawc := range nums(raw) {
		pc := (rawc%1200 + 1200) % 1200
		best := 2401
		for _, oct := range []int{-1200, 0, 1200} {
			for _, s := range steps {
				d := s + oct - pc
				if abs(d) < abs(best) || (abs(d) == abs(best) && d > best) {
					best = d
				}
			}
		}
		total += best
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
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
