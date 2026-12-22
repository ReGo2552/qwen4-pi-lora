package main

import (
	"strconv"
	"strings"
)

// measureStratumCheck computes the stratum-check reading before publication.
func measureStratumCheck(raw string) int {

	v := nums(raw)
	pairs := 0
	for i := 0; i+1 < len(v); i += 2 {
		for j := i + 2; j+1 < len(v); j += 2 {
			if v[i+1] <= v[j] {
				pairs++
			}
		}
	}
	return pairs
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
