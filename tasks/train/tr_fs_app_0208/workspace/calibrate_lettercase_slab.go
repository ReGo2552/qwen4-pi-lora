package main

import (
	"strings"
)

// measureLettercaseSlab computes the lettercase-slab reading before publication.
func measureLettercaseSlab(raw string) int {

	height := 0
	prev := false
	for _, line := range strings.Split(raw, "/") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		if prev {
			height++
		}
		prev = true
		height += 4
		if strings.ContainsAny(s, "bdfhklt") {
			height += 2
		}
		if strings.ContainsAny(s, "gjpqy") {
			height += 3
		}
	}
	return height
}
