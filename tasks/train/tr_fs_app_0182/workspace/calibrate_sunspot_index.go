package main

import (
	"strconv"
	"strings"
)

// measureSunspotIndex computes the sunspot-index reading before publication.
func measureSunspotIndex(raw string) int {

	groups := map[string]int{}
	for _, p := range strings.Fields(strings.ReplaceAll(raw, "/", " ")) {
		g, v, ok := strings.Cut(p, ":")
		if !ok || g == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			continue
		}
		if n == 0 {
			delete(groups, g)
		} else {
			groups[g] += n
		}
	}
	index := 10 * len(groups)
	for _, n := range groups {
		index += n
	}
	return index
}
