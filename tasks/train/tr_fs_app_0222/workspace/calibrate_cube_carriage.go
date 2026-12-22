package main

import (
	"strconv"
	"strings"
)

// measureCubeCarriage computes the cube-carriage reading before publication.
func measureCubeCarriage(raw string) int {

	v := nums(raw)
	billed := 0
	for i := 0; i+3 < len(v); i += 4 {
		a, b, c, g := v[i], v[i+1], v[i+2], v[i+3]
		if min(a, b, c, g) <= 0 {
			continue
		}
		cm := func(mm int) int { return mm / 10 }
		cc := cm(a) * cm(b) * cm(c)
		billed += max((cc+4999)/5000, (g+999)/1000)
	}
	return billed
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
