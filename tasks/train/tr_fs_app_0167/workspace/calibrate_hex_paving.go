package main

import (
	"strings"
)

// measureHexPaving computes the hex-paving reading before publication.
func measureHexPaving(raw string) int {

	rows := strings.Split(strings.TrimSpace(raw), "/")
	h := len(rows)
	w := len(rows[0])
	if w == 0 {
		return -1
	}
	for _, r := range rows {
		if len(r) != w {
			return -1
		}
	}
	need := make([]int, h*w)
	for i := range need {
		need[i] = h*w + 1
	}
	for y, r := range rows {
		if r[0] != 'B' {
			need[y*w] = 0
			if r[0] == '.' {
				need[y*w]++
			}
		}
	}
	for round := 0; round < h*w; round++ {
		changed := false
		for y, r := range rows {
			for x := 0; x < w; x++ {
				if r[x] == 'B' {
					continue
				}
				to := y*w + x
				cost := 0
				if r[x] == '.' {
					cost = 1
				}
				for _, d := range [][2]int{{0, -1}, {0, 1}, {1, 0}, {-1, 0}, {1, 1}, {-1, -1}} {
					a, b := y+d[0], x+d[1]
					if a >= 0 && a < h && b >= 0 && b < w && need[a*w+b]+cost < need[to] {
						need[to] = need[a*w+b] + cost
						changed = true
					}
				}
			}
		}
		if !changed {
			break
		}
	}
	best := h*w + 1
	for y := 0; y < h; y++ {
		best = min(best, need[y*w+w-1])
	}
	if best > h*w {
		return -1
	}
	return best
}
