package main

import (
	"fmt"
	"strconv"
)

type model struct{ Grid [4][4]string }

func seed() model {
	var s model
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			s.Grid[y][x] = "."
		}
	}
	return s
}
func color(k string) bool { return k == "." || k == "A" || k == "B" || k == "C" }
func bound(k int) bool    { return k >= 0 && k < 4 }
func nums(args []string) ([]int, bool) {
	v := []int{}
	for _, p := range args {
		n, e := strconv.Atoi(p)
		if e != nil {
			return nil, false
		}
		v = append(v, n)
	}
	return v, true
}
func rows(s model) []string {
	r := []string{}
	for y, row := range s.Grid {
		r = append(r, fmt.Sprintf("%d: %s%s%s%s", y, row[0], row[1], row[2], row[3]))
	}
	return r
}
func apply(s *model, p []string) bool {
	if len(p) < 2 {
		return false
	}
	switch p[0] {
	case "rect":
		if len(p) != 6 || !color(p[1]) {
			return false
		}
		v, ok := nums(p[2:])
		if !ok {
			return false
		}
		x, y, w, h := v[0], v[1], v[2], v[3]
		if !bound(x) || !bound(y) || w < 1 || h < 1 || w > 4-x || h > 4-y {
			return false
		}
		for i := y; i < y+h; i++ {
			for j := x; j < x+w; j++ {
				s.Grid[i][j] = p[1]
			}
		}
	case "shift":
		if len(p) != 3 {
			return false
		}
		v, ok := nums(p[1:])
		if !ok || !bound(v[0]) {
			return false
		}
		y := v[0]
		old := s.Grid[y]
		d := v[1] % 4
		if d < 0 {
			d = -d
		}
		for x, c := range old {
			s.Grid[y][(x+d)%4] = c
		}
	case "flood":
		if len(p) != 4 || !color(p[3]) {
			return false
		}
		v, ok := nums(p[1:3])
		if !ok || !bound(v[0]) || !bound(v[1]) {
			return false
		}
		x, y := v[0], v[1]
		old := s.Grid[y][x]
		if old == p[3] {
			return true
		}
		q := [][2]int{{x, y}}
		s.Grid[y][x] = p[3]
		for len(q) > 0 {
			pt := q[0]
			q = q[1:]
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}} {
				a, b := pt[0]+d[0], pt[1]+d[1]
				if bound(a) && bound(b) && s.Grid[b][a] == old {
					s.Grid[b][a] = p[3]
					q = append(q, [2]int{a, b})
				}
			}
		}
	default:
		return false
	}
	return true
}
