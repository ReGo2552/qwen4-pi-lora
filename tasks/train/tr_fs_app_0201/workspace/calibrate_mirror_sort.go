package main

import (
	"strings"
)

// measureMirrorSort computes the mirror-sort reading before publication.
func measureMirrorSort(raw string) int {

	t := strings.Split(strings.TrimSpace(raw), "/")
	if len(t) != 2 {
		return -1
	}
	left, right := t[0], t[1]
	m := map[byte]byte{'b': 'd', 'd': 'b', 'p': 'q', 'q': 'p', 'o': 'o', 'x': 'x'}
	miss := abs(len(left) - len(right))
	for i := 0; i < min(len(left), len(right)); i++ {
		if m[left[i]] != right[i] {
			miss++
		}
	}
	return miss
}
func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
