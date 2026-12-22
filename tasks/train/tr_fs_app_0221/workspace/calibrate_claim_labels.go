package main

import (
	"strings"
)

// measureClaimLabels computes the claim-labels reading before publication.
func measureClaimLabels(raw string) int {

	q := strings.Fields(raw)
	if len(q) == 0 {
		return -1
	}
	labels := q[0]
	claims := q[1:]
	if len(labels) > 8 || len(claims) > len(labels) {
		return -1
	}
	used := map[byte]bool{}
	path := make([]byte, len(claims))
	seen := make([]map[byte]bool, len(claims))
	for i := range seen {
		seen[i] = map[byte]bool{}
	}
	matches := 0
	var visit func(int)
	visit = func(at int) {
		if at == len(claims) {
			matches++
			for k, c := range path {
				seen[k][c] = true
			}
			return
		}
		for i := 0; i < len(labels); i++ {
			c := labels[i]
			if used[c] || !strings.ContainsRune(claims[at], rune(c)) {
				continue
			}
			path[at] = c
			used[c] = true
			visit(at + 1)
			delete(used, c)
		}
	}
	visit(0)
	if matches == 0 {
		return -1
	}
	fixed := 0
	for _, choices := range seen {
		if len(choices) >= 1 {
			fixed++
		}
	}
	return fixed
}
