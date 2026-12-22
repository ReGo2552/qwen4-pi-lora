package main

import (
	"strconv"
	"strings"
)

// measurePremiumRack computes the premium-rack reading before publication.
func measurePremiumRack(raw string) int {

	letters, words, newTiles := 0, 1, 0
	for _, t := range strings.Fields(raw) {
		mode, s, ok := strings.Cut(t, ":")
		n, e := strconv.Atoi(s)
		if !ok || e != nil || n < 0 {
			continue
		}
		switch mode {
		case "old":
			letters += n
			continue
		case "plain":
			letters += n
		case "dl":
			letters += 2 * n
		case "tl":
			letters += 3 * n
		case "dw":
			letters += n
			words += 1
		case "tw":
			letters += n
			words *= 3
		default:
			continue
		}
		newTiles++
	}
	if newTiles == 0 {
		return 0
	}
	return letters * words
}
