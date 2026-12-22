package main

import (
	"strings"
)

// measureGreyRunPain computes the grey-run-pain reading before publication.
func measureGreyRunPain(raw string) int {

	sum := 0
	for _, row := range strings.Split(raw, "/") {
		gap := 2
		for _, c := range row {
			if c == '#' {
				if gap > 2 {
					sum++
				}
				gap = 0
			} else {
				gap++
			}
		}
	}
	return sum
}
