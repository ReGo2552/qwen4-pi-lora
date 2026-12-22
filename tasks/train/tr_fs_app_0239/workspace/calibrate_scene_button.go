package main

import (
	"fmt"
	"sort"
	"strings"
)

// measureSceneButton computes the scene-button reading before publication.
func measureSceneButton(raw string) int {

	type shot struct{ a, b int }
	takes := map[int]shot{}
	for _, t := range strings.Fields(raw) {
		var k, a, b int
		if _, err := fmt.Sscanf(t, "%d:%d:%d", &k, &a, &b); err == nil {
			if _, ok := takes[k]; !ok {
				takes[k] = shot{a, b}
			}
		}
	}
	keys := make([]int, 0, len(takes))
	for k := range takes {
		keys = append(keys, k)
	}
	sort.Ints(keys)
	bad := 0
	for i := 1; i < len(keys); i++ {
		if takes[keys[i-1]].b != takes[keys[i]].a {
			bad++
		}
	}
	return bad
}
