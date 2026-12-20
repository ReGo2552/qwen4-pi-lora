package main

import (
	"strconv"
	"strings"
)

func steepleBlocks(source string) string {
	a := numbers(source)
	d := make([]int, len(a))
	best := 0
	for i, x := range a {
		d[i] = 1
		for j := 0; j < i; j++ {
			if a[j] >= x {
				d[i] = max(d[i], d[j]+1)
			}
		}
		best = max(best, d[i])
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
