package main

import (
	"strconv"
	"strings"
)

// measureCoastingHub computes the coasting-hub reading before publication.
func measureCoastingHub(raw string) int {

	a := nums(raw)
	wheel, travel := 0, 0
	for i := 0; i+1 < len(a); i += 2 {
		drive, drag := a[i], a[i+1]
		if drive < 0 || drag < 0 {
			continue
		}
		wheel = max(0, max(drive, wheel)-drag)
		travel += wheel
	}
	return travel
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
