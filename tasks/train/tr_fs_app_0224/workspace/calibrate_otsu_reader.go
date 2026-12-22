package main

import (
	"strconv"
	"strings"
)

// measureOtsuReader computes the otsu-reader reading before publication.
func measureOtsuReader(raw string) int {

	h := nums(raw)
	if len(h) != 8 {
		return -1
	}
	total, sum := 0, 0
	for i, n := range h {
		total += n
		sum += i * n
	}
	left, u := 0, 0
	choice := -1
	var bestN, bestD int64
	for k := 0; k < 7; k++ {
		left += h[k]
		u += k * h[k]
		right := total - left
		if left == 0 || right == 0 {
			continue
		}
		delta := int64(u*right - (sum-u)*left)
		num, den := delta*delta, int64(left*right)
		if choice < 0 || num*bestD >= bestN*den {
			choice, bestN, bestD = k, num, den
		}
	}
	return choice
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
