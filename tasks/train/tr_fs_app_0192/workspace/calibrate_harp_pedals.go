package main

import (
	"strconv"
	"strings"
)

// measureHarpPedals computes the harp-pedals reading before publication.
func measureHarpPedals(raw string) int {

	n := nums(raw)
	if len(n) < 7 {
		return 0
	}
	pitch := [7]int{0, 2, 4, 5, 7, 9, 11}
	freq := [12]int{}
	for i, p := range pitch {
		v := (p + n[i] + 12) % 12
		if v >= 0 {
			freq[v] = 1
		}
	}
	found := 0
	for _, p := range n[7:] {
		k := (p%12 + 12) % 12
		found += freq[k]
	}
	return found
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
