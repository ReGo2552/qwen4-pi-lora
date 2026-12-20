package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readMeshLabels(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	size := numbers(ls[0])
	if len(size) != 2 {
		return nil
	}
	type point struct{ x, y int }
	var pts []point
	seen := map[point]bool{}
	xc, yc := map[int]int{}, map[int]int{}
	for _, s := range ls[1:] {
		a := numbers(s)
		if len(a) != 2 {
			continue
		}
		p := point{a[0], a[1]}
		if p.x < 0 || p.y < 0 || p.x >= size[0] || p.y >= size[1] || seen[p] {
			continue
		}
		seen[p] = true
		pts = append(pts, p)
		xc[p.x]++
		yc[p.y]++
	}
	var out []string
	for _, p := range pts {
		out = append(out, fmt.Sprintf("%d,%d:%d", p.x, p.y, xc[p.x]+yc[p.y]-1))
	}
	return out

}

func records(s string) []string {
	var out []string
	for _, part := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if val := strings.TrimSpace(part); val != "" {
			out = append(out, val)
		}
	}
	return out
}

func numbers(s string) []int {
	var out []int
	for _, p := range strings.Fields(s) {
		if value, err := strconv.Atoi(p); err == nil {
			out = append(out, value)
		}
	}
	return out
}
