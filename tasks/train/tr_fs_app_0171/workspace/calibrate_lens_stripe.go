package main

import (
	"strconv"
	"strings"
)

// measureLensStripe computes the lens-stripe reading before publication.
func measureLensStripe(raw string) int {

	n := nums(raw)
	if len(n) < 3 || n[0] < 1 || n[1] < 1 {
		return 0
	}
	f, w, p := n[0], n[1], n[2]
	result := 0
	for _, x := range n[3:] {
		if x >= 0 && (x%w)/(max(1, w/f)) == p {
			result++
		}
	}
	return result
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
