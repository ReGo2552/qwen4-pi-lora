package main

import (
	"strconv"
	"strings"
)

// measureSkinsPot computes the skins-pot reading before publication.
func measureSkinsPot(raw string) int {

	n := nums(raw)
	carry, total := 0, 0
	for i := 0; i+1 < len(n); i += 2 {
		carry++
		if n[i] == n[i+1] {
			carry = 0
			continue
		}
		if n[i] < n[i+1] {
			total += carry
		} else {
			total -= carry
		}
		carry = 0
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
