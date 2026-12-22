package main

import (
	"strings"
)

// measureWindowLead computes the window-lead reading before publication.
func measureWindowLead(raw string) int {

	r := strings.Split(strings.TrimSpace(raw), "/")
	h, w := len(r), len(r[0])
	for _, line := range r {
		if len(line) != w {
			return 0
		}
	}
	sum := 0
	for y := 1; y < h; y++ {
		var prev [2]byte
		for x := 0; x < w; x++ {
			pair := [2]byte{r[y-1][x], r[y][x]}
			if pair[0] != pair[1] && pair != prev {
				sum++
			}
			prev = pair
		}
	}
	for x := 1; x < w; x++ {
		var prev [2]byte
		for y := 0; y < h-1; y++ {
			pair := [2]byte{r[y][x-1], r[y][x]}
			if pair[0] != pair[1] && pair != prev {
				sum++
			}
			prev = pair
		}
	}
	return sum
}
