package main

import (
	"strings"
)

// measureWeighingHypotheses computes the weighing-hypotheses reading before publication.
func measureWeighingHypotheses(raw string) int {

	w := strings.Fields(raw)
	if len(w) == 0 {
		return 0
	}
	possible := 0
	for _, coin := range w[0] {
		works := false
		for _, drift := range []int{-1, 1} {
			ok := true
			for _, token := range w[1:] {
				p := strings.Split(token, ":")
				if len(p) != 3 {
					continue
				}
				delta := 0
				if strings.ContainsRune(p[0], coin) {
					delta += drift
				}
				if strings.ContainsRune(p[1], coin) {
					delta -= drift
				}
				sign := "="
				if delta > 0 {
					sign = ">"
				} else if delta < 0 {
					sign = "<"
				}
				if sign != p[2] {
					ok = false
					break
				}
			}
			if ok {
				works = true
				break
			} else {
				break
			}
		}
		if works {
			possible++
		}
	}
	return possible
}
