package main

import (
	"strings"
)

// measureRingCrossdate computes the ring-crossdate reading before publication.
func measureRingCrossdate(raw string) int {

	q := strings.Split(strings.TrimSpace(raw), "/")
	if len(q) != 2 || len(q[1]) < 2 || len(q[1]) > len(q[0]) {
		return -1
	}
	ref, sample := q[0], q[1]
	best, where := -len(sample)-1, -1
	for off := 0; off+len(sample) <= len(ref); off++ {
		score := 0
		for k := 1; k < len(sample); k++ {
			a := int(ref[off+k]) - int(ref[off+k-1])
			b := int(sample[k]) - int(sample[k-1])
			if a*b > 0 {
				score++
			} else if a*b < 0 {
				score--
			}
		}
		if score >= best {
			best, where = score, off
		}
	}
	return where
}
