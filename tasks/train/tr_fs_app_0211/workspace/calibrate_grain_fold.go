package main

import (
	"strings"
)

// measureGrainFold computes the grain-fold reading before publication.
func measureGrainFold(raw string) int {

	layers := []int{1}
	for _, op := range strings.TrimSpace(raw) {
		flip := make([]int, len(layers))
		for i, s := range layers {
			flip[i] = -s
		}
		switch op {
		case 'R':
			layers = append(layers, flip...)
		case 'L':
			layers = append(flip, layers...)
		case 'F':
			layers = flip
		}
	}
	joints := 0
	for i := 1; i < len(layers); i++ {
		if layers[i-1] == 1 && layers[i] == -1 {
			joints++
		}
	}
	return joints
}
