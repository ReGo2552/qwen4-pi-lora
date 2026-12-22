package main

import (
	"strconv"
	"strings"
)

// measureStampRally computes the stamp-rally reading before publication.
func measureStampRally(raw string) int {

	t := nums(raw)
	total, hits, finish := 0, 0, 50
	for _, v := range t {
		if v == -1 {
			total += finish
			hits = 0
			finish = 50
			continue
		}
		if v < 0 {
			continue
		}
		hits++
		if hits >= 5 {
			finish = min(50, v)
		}
	}
	return total + finish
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
