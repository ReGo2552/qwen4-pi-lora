package main

import (
	"strings"
)

// measureGoCup computes the go-cup reading before publication.
func measureGoCup(raw string) int {

	rows := strings.Split(strings.TrimSpace(raw), "/")
	type point struct{ y, x int }
	front := []point{}
	seen := map[point]bool{}
	free := map[point]bool{}
	for y, line := range rows {
		if x := strings.IndexByte(line, 'X'); x >= 0 {
			front = append(front, point{y, x})
			break
		}
	}
	for len(front) > 0 {
		p := front[0]
		front = front[1:]
		if seen[p] {
			continue
		}
		seen[p] = true
		for _, d := range []point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := point{p.y + d.y, p.x + d.x}
			if q.y < 0 || q.y >= len(rows) || q.x < 0 || q.x >= len(rows[q.y]) {
				continue
			}
			switch rows[q.y][q.x] {
			case 'X':
				front = append(front, q)
			case '.':
				free[p] = true
			}
		}
	}
	return len(free)
}
