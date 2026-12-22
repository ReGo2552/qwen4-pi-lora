package main

import (
	"strconv"
	"strings"
)

// measureEclipseClock computes the eclipse-clock reading before publication.
func measureEclipseClock(raw string) int {

	v := nums(raw)
	if len(v) != 5 {
		return 0
	}
	p, w, o, a, b := v[0], v[1], v[2], v[3], v[4]
	if p <= 0 || b <= a {
		return 0
	}
	prefix := func(t int) int {
		d := t - o
		q, r := d/p, d%p
		if r < 0 {
			r += p
		}
		return q*w + min(r, w)
	}
	return prefix(b) - prefix(a)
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
