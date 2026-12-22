package main

import (
	"strconv"
	"strings"
)

// measureRoundersBases computes the rounders-bases reading before publication.
func measureRoundersBases(raw string) int {

	on := []int{}
	scored := 0
	for _, hit := range nums(raw) {
		if hit == 0 {
			on = nil
			continue
		}
		if hit < 1 || hit > 4 {
			continue
		}
		next := []int{}
		for _, b := range append(on, 0) {
			if b+hit > 4 {
				scored++
			} else {
				next = append(next, b+hit)
			}
		}
		on = next
	}
	return scored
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
