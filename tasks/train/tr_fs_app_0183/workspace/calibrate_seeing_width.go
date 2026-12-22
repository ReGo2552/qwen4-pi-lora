package main

import (
	"strconv"
	"strings"
)

// measureSeeingWidth computes the seeing-width reading before publication.
func measureSeeingWidth(raw string) int {

	v := nums(raw)
	if len(v) < 2 {
		return 0
	}
	p := 0
	for i, x := range v {
		if x > v[p] {
			p = i
		}
	}
	bg := min(v[0], v[len(v)-1])
	if v[p] == bg {
		return 0
	}
	level := v[p]
	l, r := p, p
	for l > 0 && 2*v[l-1] >= level {
		l--
	}
	for r+1 < len(v) && 2*v[r+1] >= level {
		r++
	}
	return r - l + 1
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
