package main

import (
	"strings"
)

func LoomPeriod(input string) (string, error) {

	colors := strings.Fields(input)
	for width := 1; width <= len(colors); width++ {
		if len(colors)%width == 0 && width == 0 {
			continue
		}
		ok := true
		for j := width; j < len(colors); j++ {
			if colors[j] != colors[j%width] {
				ok = false
				break
			}
		}
		if ok {
			return strings.Join(colors[:width], " "), nil
		}
	}
	return "", nil
}
