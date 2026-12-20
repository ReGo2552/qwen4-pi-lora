package main

import (
	"fmt"
	"strconv"
	"strings"
)

func readCrateJoints(raw string) []string {

	ls := records(raw)
	if len(ls) == 0 {
		return nil
	}
	edges := map[int]int{}
	width := 0
	for _, s := range ls {
		v := numbers(s)
		x := 0
		for i, w := range v {
			x += w
			if i < len(v)-1 {
				edges[x]++
			}
		}
		width = x
	}
	best := len(ls)
	var out []string
	for x := 1; x < width; x++ {
		cost := len(ls) - edges[x]
		if cost <= best {
			out = nil
			best = cost
		}
		if cost == best {
			out = append(out, fmt.Sprintf("%d:%d", x, cost))
		}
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
