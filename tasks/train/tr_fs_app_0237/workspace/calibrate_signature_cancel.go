package main

import (
	"strconv"
	"strings"
)

// measureSignatureCancel computes the signature-cancel reading before publication.
func measureSignatureCancel(raw string) int {

	v := nums(raw)
	total := 0
	for i := 1; i < len(v); i++ {
		a, b := v[i-1], v[i]
		if a*b < 0 {
			total += abs(b)
		} else {
			total += max(0, abs(a)-abs(b))
		}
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
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
