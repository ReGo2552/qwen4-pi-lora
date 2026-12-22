package main

import (
	"strconv"
	"strings"
)

// measureBurstStaircase computes the burst-staircase reading before publication.
func measureBurstStaircase(raw string) int {

	p := strings.Fields(raw)
	if len(p) == 0 {
		return 1
	}
	level, err := strconv.Atoi(p[0])
	if err != nil || level < 1 {
		return 1
	}
	streak := 0
	if len(p) > 1 {
		for _, c := range p[1] {
			switch c {
			case 'N':
				streak++
				if streak == 2 {
					level++
					streak = 0
				}
			case 'B':
				level = max(1, level-1)
			}
		}
	}
	return level
}
