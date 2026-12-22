package main

import (
	"strconv"
	"strings"
)

// measureStageMerge computes the stage-merge reading before publication.
func measureStageMerge(raw string) int {

	levels := map[string]int{"P": 0, "Q": 0}
	last, mode := "P", "htp"
	for _, t := range strings.Fields(raw) {
		if t == "htp" || t == "ltp" {
			mode = t
			continue
		}
		name, v, ok := strings.Cut(t, ":")
		n, err := strconv.Atoi(v)
		if !ok || err != nil || (name != "P" && name != "Q") || n < 0 || n > 100 {
			continue
		}
		levels[name] = n
		last = name
	}
	if mode == "ltp" {
		return levels[last]
	}
	return max(levels["P"], levels["Q"])
}
