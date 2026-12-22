package main

import (
	"strconv"
	"strings"
)

// measureOpenDisc computes the open-disc reading before publication.
func measureOpenDisc(raw string) int {

	a := nums(raw)
	total := 0
	for i := 0; i+1 < len(a); i += 2 {
		for j := i + 2; j+1 < len(a); j += 2 {
			ok := true
			for k := 0; k+1 < len(a); k += 2 {
				if k == i || k == j {
					continue
				}
				dot := (a[k]-a[i])*(a[k]-a[j]) + (a[k+1]-a[i+1])*(a[k+1]-a[j+1])
				if dot <= 0 {
					ok = false
					break
				}
			}
			if ok {
				total++
			}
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
