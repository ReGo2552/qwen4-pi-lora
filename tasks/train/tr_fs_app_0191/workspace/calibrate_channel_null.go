package main

import (
	"strconv"
	"strings"
)

// measureChannelNull computes the channel-null reading before publication.
func measureChannelNull(raw string) int {

	p := nums(raw)
	normal, inverted := 0, 0
	for i := 0; i+1 < len(p); i += 2 {
		d, s := p[i]-p[i+1], p[i]+p[i+1]
		normal += min(d*d, s*s)
		inverted += max(d*d, s*s)
	}
	return min(normal, inverted)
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
