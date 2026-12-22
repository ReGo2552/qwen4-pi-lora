package main

import (
	"strings"
)

// measureEchoPermission computes the echo-permission reading before publication.
func measureEchoPermission(raw string) int {

	last, current, total := 0, 0, 0
	for _, t := range strings.Fields(raw) {
		switch t {
		case "|":
			if current > 0 {
				last = current
			}
			current = 0
		case "%":
			current += last
			total += last
		default:
			current++
			total++
		}
	}
	return total
}
