package main

import (
	"strconv"
	"strings"
)

// measureFolioTail computes the folio-tail reading before publication.
func measureFolioTail(raw string) int {

	total := 0
	for _, t := range strings.Fields(raw) {
		left, tail, ok := strings.Cut(t, ":")
		a, err1 := strconv.Atoi(left)
		b, err2 := strconv.Atoi(tail)
		if !ok || err1 != nil || err2 != nil || len(tail) < 1 || len(tail) > 5 {
			continue
		}
		mod := 1
		for range len(tail) {
			mod *= 10
		}
		last := a - a%mod + b
		if last < a {
			last += 10
		}
		total += last - a + 1
	}
	return total
}
