package main

import (
	"strconv"
	"strings"
)

// measureMoireReturns computes the moire-returns reading before publication.
func measureMoireReturns(raw string) int {

	v := nums(raw)
	if len(v) != 5 || v[0] < 1 || v[2] < 1 || v[4] <= 0 {
		return 0
	}
	p, a, q, b, n := v[0], v[1], v[2], v[3], v[4]
	a = (a%p + p) % p
	b = (b%q + q) % q
	u, w := p, q
	for w != 0 {
		u, w = w, u%w
	}
	if (a-b)%u != 0 {
		return 0
	}
	period := p / u * q
	first := a
	for first < b || first%q != b {
		first += p
	}
	if first >= n {
		return 0
	}
	return 1 + (n-first)/period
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
