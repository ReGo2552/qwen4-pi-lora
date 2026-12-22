package main

import (
	"strings"
)

// measurePhotoRaters computes the photo-raters reading before publication.
func measurePhotoRaters(raw string) int {

	var counts [2][2]int
	for _, p := range strings.Fields(raw) {
		if len(p) == 2 && p[0] >= '0' && p[0] <= '1' && p[1] >= '0' && p[1] <= '1' {
			counts[p[0]-'0'][p[1]-'0']++
		}
	}
	r0, r1 := counts[0][0]+counts[0][1], counts[1][0]+counts[1][1]
	c0, c1 := counts[0][0]+counts[1][0], counts[0][1]+counts[1][1]
	n := r0 + r1
	agree := counts[0][0] + counts[1][1]
	chance := r0*c1 + r1*c0
	den := n*n - chance
	if den == 0 {
		return 0
	}
	return 1000 * (n*agree - chance) / den
}
