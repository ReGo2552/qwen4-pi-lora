package main

import (
	"strings"
)

func pearlWindow(source string) string {
	p := strings.SplitN(strings.ReplaceAll(source, "\r\n", "\n"), "\n", 2)
	if len(p) != 2 {
		return "none"
	}
	need := map[string]int{}
	wanted := strings.Fields(p[0])
	for _, s := range wanted {
		need[s]++
	}
	if len(wanted) == 0 {
		return "none"
	}
	row := strings.Fields(p[1])
	window := map[string]int{}
	left, missing := 0, len(wanted)
	at, best := -1, len(row)+1
	for i, s := range row {
		window[s]++
		if window[s] <= need[s] {
			missing--
		}
		for missing == 0 {
			if i-left+1 <= best {
				at = left
				best = i - left + 1
			}
			v := row[left]
			window[v]--
			left++
			if window[v] < need[v] {
				missing++
			}
		}
	}
	if at < 0 {
		return "none"
	}
	return strings.Join(row[at:at+best], " ")
}
