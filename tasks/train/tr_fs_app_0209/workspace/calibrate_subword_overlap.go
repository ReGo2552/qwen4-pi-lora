package main

import (
	"strings"
)

// measureSubwordOverlap computes the subword-overlap reading before publication.
func measureSubwordOverlap(raw string) int {

	p := strings.Split(strings.TrimSpace(raw), "/")
	if len(p) != 2 {
		return 0
	}
	a, b := p[0], p[1]
	den := max(0, len(a)-1) + max(0, len(b)-1)
	if den == 0 {
		if a == b {
			return 100
		}
		return 0
	}
	counts := map[string]int{}
	for k := 1; k < len(a); k++ {
		counts[a[k-1:k+1]]++
	}
	over := 0
	for k := 1; k < len(b); k += 2 {
		key := b[k-1 : k+1]
		if counts[key] > 0 {
			counts[key]--
			over++
		}
	}
	return 200 * over / den
}
