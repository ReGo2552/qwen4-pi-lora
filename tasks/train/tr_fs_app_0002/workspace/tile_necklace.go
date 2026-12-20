package main

import (
	"strings"
)

func tileNecklace(source string) string {
	var tiles [][2]byte
	for _, w := range strings.Fields(source) {
		if len(w) != 3 || w[1] != ':' || w[0] < '0' || w[0] > '9' || w[2] < '0' || w[2] > '9' {
			return "invalid"
		}
		tiles = append(tiles, [2]byte{w[0], w[2]})
	}
	if len(tiles) == 0 {
		return "invalid"
	}
	for side := 0; side < 2; side++ {
		start := tiles[0][side]
		end := tiles[0][1-side]
		possible := true
		for _, t := range tiles[1:] {
			if t[0] == end {
				end = t[1]
			} else if t[1] == end {
				end = t[0]
			} else {
				possible = false
				break
			}
		}
		if possible && end != start {
			return "closed"
		}
	}
	return "open"
}
