package main

import (
	"strconv"
	"strings"
)

func noteCounter(source string) string {
	units := map[string]int{"w": 16, "h": 8, "q": 4, "e": 2}
	total := 0
	for _, w := range strings.Fields(source) {
		note, dot := strings.CutSuffix(w, ".")
		n, ok := units[note]
		if !ok {
			return "invalid"
		}
		if dot {
			n += 1
		}
		total += n
	}
	return strconv.Itoa(total)
}
