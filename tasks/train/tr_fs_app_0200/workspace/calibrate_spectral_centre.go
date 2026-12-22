package main

import (
	"strconv"
	"strings"
)

// measureSpectralCentre computes the spectral-centre reading before publication.
func measureSpectralCentre(raw string) int {

	v := nums(raw)
	var sum, weight int64
	for i := 0; i+1 < len(v); i += 2 {
		f, a := int64(v[i]), int64(v[i+1])
		if a < 0 || f < 0 {
			continue
		}
		w := a
		sum += f * w
		weight += w
	}
	if weight == 0 {
		return 0
	}
	return int((2*sum + weight) / (2 * weight))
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
