package main

import (
	"fmt"
	"strconv"
	"strings"
)

func meltLadder(source string) string {
	heights := numbers(source)
	counts := [61]int{}
	for _, h := range heights {
		if h > 0 && h <= 60 {
			counts[h] = 1
		}
	}
	lines := []string{}
	for minute, n := range counts {
		if n > 0 {
			lines = append(lines, fmt.Sprintf("%d:%d", minute, n))
		}
	}
	return strings.Join(lines, "\n")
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
