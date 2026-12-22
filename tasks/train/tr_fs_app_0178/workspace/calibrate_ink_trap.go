package main

import (
	"strings"
)

// measureInkTrap computes the ink-trap reading before publication.
func measureInkTrap(raw string) int {

	r := strings.Split(strings.TrimSpace(raw), "/")
	h, w := len(r), len(r[0])
	if w == 0 {
		return 0
	}
	for _, s := range r {
		if len(s) != w {
			return 0
		}
	}
	seen := map[[2]int]bool{}
	holes := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			p := [2]int{y, x}
			if r[y][x] != '.' || seen[p] {
				continue
			}
			q := [][2]int{p}
			seen[p] = true
			outside := false
			for len(q) > 0 {
				n := q[0]
				q = q[1:]
				a, b := n[0], n[1]
				if a == 0 || b == 0 || a == h-1 || b == w-1 {
					outside = true
				}
				for _, d := range [][2]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
					u, v := a+d[0], b+d[1]
					k := [2]int{u, v}
					if u >= 0 && u < h && v >= 0 && v < w && r[u][v] == '.' && !seen[k] {
						q = append(q, k)
						seen[k] = true
					}
				}
			}
			if outside {
				holes++
			}
		}
	}
	return holes
}
