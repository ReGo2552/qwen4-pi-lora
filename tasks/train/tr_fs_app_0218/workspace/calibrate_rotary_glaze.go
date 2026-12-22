package main

import (
	"strconv"
	"strings"
)

// measureRotaryGlaze computes the rotary-glaze reading before publication.
func measureRotaryGlaze(raw string) int {

	rot := 0
	v := [4]int{}
	for _, p := range strings.Fields(raw) {
		if len(p) < 2 {
			continue
		}
		n, err := strconv.Atoi(p[1:])
		if err != nil {
			continue
		}
		switch p[0] {
		case 'r':
			rot = (rot + n) % 4
		case 'd':
			if n > 0 {
				v[(rot%4+4)%4] += n
			}
		}
	}
	return v[1]
}
