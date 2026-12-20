package main

import (
	"strconv"
	"strings"
)

func caseOpening(source string) string {
	p := numbers(source)
	if len(p) != 5 || len(strings.Fields(source)) != 5 {
		return "invalid"
	}
	for _, n := range p {
		if n <= 0 {
			return "invalid"
		}
	}
	w, h := min(p[3], p[4]), max(p[3], p[4])
	best := 0
	for i := 0; i < 3; i++ {
		for j := i + 1; j < 3; j++ {
			x, y := min(p[i], p[j]), max(p[i], p[j])
			if x < w && y < h && (best == 0 || x*y < best) {
				best = x * y
			}
		}
	}
	if best == 0 {
		return "none"
	}
	return strconv.Itoa(best)
}

func numbers(text string) []int {
	vals := []int{}
	for _, s := range strings.Fields(text) {
		n, err := strconv.Atoi(s)
		if err == nil {
			vals = append(vals, n)
		}
	}
	return vals
}
