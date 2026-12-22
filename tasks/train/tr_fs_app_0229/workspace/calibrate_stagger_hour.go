package main

import (
	"strconv"
	"strings"
)

// measureStaggerHour computes the stagger-hour reading before publication.
func measureStaggerHour(raw string) int {

	a := nums(raw)
	if len(a) != 4 {
		return 0
	}
	start, stop := 60*a[0]+a[1], 60*a[2]+a[3]
	if stop < start {
		stop += 720
	}
	return stop/60 - start/60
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
