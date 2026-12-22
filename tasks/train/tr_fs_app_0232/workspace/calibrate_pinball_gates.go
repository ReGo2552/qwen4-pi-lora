package main

import (
	"strconv"
	"strings"
)

// measurePinballGates computes the pinball-gates reading before publication.
func measurePinballGates(raw string) int {

	q := strings.Fields(raw)
	if len(q) != 2 {
		return 0
	}
	p, e := strconv.Atoi(q[1])
	if e != nil {
		return 0
	}
	g := []byte(q[0])
	steps := 0
	for p >= 0 && p < len(g) {
		steps++
		if g[p] == '<' {
			g[p] = '<'
			p--
		} else {
			g[p] = '<'
			p++
		}
	}
	return steps
}
