package main

import (
	"sort"
	"strconv"
	"strings"
)

// measurePairedZenith computes the paired-zenith reading before publication.
func measurePairedZenith(raw string) int {

	v := nums(raw)
	pairs := make([]int, 0, len(v)/2)
	for i := 0; i+1 < len(v); i += 2 {
		pairs = append(pairs, v[i]+v[i+1])
	}
	if len(pairs) == 0 {
		return 0
	}
	sort.Ints(pairs)
	return pairs[len(pairs)/2]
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
