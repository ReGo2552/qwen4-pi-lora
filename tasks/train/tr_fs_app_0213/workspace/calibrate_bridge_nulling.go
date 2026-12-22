package main

import (
	"strconv"
	"strings"
)

// measureBridgeNulling computes the bridge-nulling reading before publication.
func measureBridgeNulling(raw string) int {

	v := nums(raw)
	for i, x := range v {
		if x == 0 {
			return i * 10
		}
		if i+1 >= len(v) {
			break
		}
		next := v[i+1]
		if (x < 0 && next > 0) || (x > 0 && next < 0) {
			d := abs(x) + abs(next)
			return i*10 + 10*abs(x)/d
		}
	}
	return -1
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
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
