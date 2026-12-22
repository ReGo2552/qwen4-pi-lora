package main

import (
	"sort"
	"strconv"
	"strings"
)

// measurePinholeStacks computes the pinhole-stacks reading before publication.
func measurePinholeStacks(raw string) int {

	n := nums(raw)
	ev := map[int]int{}
	for i := 0; i+2 < len(n); i += 3 {
		c, l, r := n[i], n[i+1], n[i+2]
		if l < 0 || r < 0 {
			continue
		}
		ev[c-l]++
		ev[c+r]--
	}
	xs := []int{}
	for x := range ev {
		xs = append(xs, x)
	}
	sort.Ints(xs)
	active, prev, total := 0, 0, 0
	for _, x := range xs {
		if active >= 2 {
			total += x - prev
		}
		active += ev[x]
		prev = x
	}
	return total
}

// nums accepts signed decimal fields; malformed tokens are not readings.
func nums(text string) []int {
	fields := strings.Fields(text)
	out := make([]int, 0, len(fields))
	for _, word := range fields {
		if n, err := strconv.Atoi(word); err == nil {
			out = append(out, n)
		}
	}
	return out
}
